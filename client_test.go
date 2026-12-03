package mailcoach_test

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/spatie/laravel-mailcoach-sdk-go"
)

func newClient(t testing.TB, handler http.HandlerFunc) *mailcoach.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := mailcoach.New("test-token", server.URL+"/nested/api/")
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestConfiguration(t *testing.T) {
	for _, endpoint := range []string{"https://example.com/nested", "https://example.com/nested/", "https://example.com/nested/api", "https://example.com/nested/api/"} {
		client, err := mailcoach.New("token", endpoint)
		if err != nil || client.Endpoint() != "https://example.com/nested/api/" {
			t.Fatalf("%s: %v, %v", endpoint, client, err)
		}
	}
	for _, endpoint := range []string{"", "example.com", "ftp://example.com", "https://user:pass@example.com", "https://example.com?token=x", "https://example.com#x", "https://example.com/a/../b"} {
		if _, err := mailcoach.New("token", endpoint); !errors.Is(err, mailcoach.ErrInvalidEndpoint) {
			t.Fatalf("%s: %v", endpoint, err)
		}
	}
	for _, test := range []struct {
		token string
		want  error
	}{{" ", mailcoach.ErrMissingToken}, {"a\nb", mailcoach.ErrInvalidToken}} {
		if _, err := mailcoach.New(test.token, "https://example.com"); !errors.Is(err, test.want) {
			t.Fatal(err)
		}
	}
	for _, timeout := range []time.Duration{0, -time.Second} {
		if _, err := mailcoach.New("token", "https://example.com", mailcoach.WithTimeout(timeout)); !errors.Is(err, mailcoach.ErrInvalidTimeout) {
			t.Fatal(err)
		}
	}
}

func TestPaginationAndResourceFields(t *testing.T) {
	var requests int
	client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Header.Get("Authorization") != "Bearer test-token" || r.Header.Get("Accept") != "application/json" {
			t.Error("missing API headers")
		}
		if r.URL.Path != "/nested/api/campaigns" {
			t.Errorf("path %s", r.URL.Path)
		}
		if requests == 1 {
			want := url.Values{"page": {"2"}, "per_page": {"7"}, "sort": {"-sent"}, "filter[name]": {"A+B & C"}}
			if !reflect.DeepEqual(r.URL.Query(), want) {
				t.Errorf("query %v", r.URL.Query())
			}
			fmt.Fprint(w, `{"data":[{"uuid":"first","name":"Draft","webview_html":null,"open_rate":12.5,"new_field":{"enabled":false}}],"links":{"next":"/nested/api/campaigns?page=3&filter%5Bname%5D=A%2BB+%26+C","prev":null},"meta":{"current_page":2,"total":8}}`)
		} else {
			if r.URL.Query().Get("page") != "3" || r.URL.Query().Get("filter[name]") != "A+B & C" {
				t.Error(r.URL.RawQuery)
			}
			fmt.Fprint(w, `{"data":[{"uuid":"second","name":"Sent","webview_html":"<p>Hello</p>"}],"links":{"next":null,"prev":"campaigns?page=2"},"meta":{"total":8}}`)
		}
	})
	page, err := client.Campaigns(t.Context(), mailcoach.ListOptions{Page: 2, PerPage: 7, Sort: "-sent", Filters: map[string]string{"name": "A+B & C"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Data) != 1 || page.Data[0].UUID != "first" || page.Data[0].OpenRate != 12.5 || page.Data[0].WebviewHTML != nil || page.Meta["total"] != float64(8) {
		t.Fatalf("page %#v", page)
	}
	data, err := json.Marshal(page.Data[0])
	if err != nil || !strings.Contains(string(data), `"new_field":{"enabled":false}`) {
		t.Fatalf("unknown field lost: %s, %v", data, err)
	}
	previous, err := page.Previous(t.Context())
	if err != nil || previous != nil {
		t.Fatalf("previous %v, %v", previous, err)
	}
	next, err := page.Next(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if next.Data[0].UUID != "second" || *next.Data[0].WebviewHTML != "<p>Hello</p>" {
		t.Fatalf("next %#v", next)
	}
	last, err := next.Next(t.Context())
	if err != nil || last != nil || requests != 2 {
		t.Fatalf("last %v, %v, requests %d", last, err, requests)
	}
}

func TestUnsafeLinksAndIdentifiersNeverSendCredentials(t *testing.T) {
	var requests atomic.Int32
	client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		fmt.Fprint(w, `{"data":[]}`)
	})
	for _, uri := range []string{"https://evil.example/api/", "//evil.example/api/", "/outside", "../outside", "/nested/api-other/", "/nested/api/%2e%2e/secret", "/nested/api/%252e%252e/secret", "/nested/api/x%2f..%2fsecret", "campaigns#fragment", "https://user:pass@evil.example/api/"} {
		if err := client.Request(t.Context(), http.MethodPost, uri, mailcoach.Attributes{"secret": true}, nil); !errors.Is(err, mailcoach.ErrUnsafeURL) {
			t.Errorf("%s: %v", uri, err)
		}
	}
	for _, id := range []string{"", " ", ".", "..", "../campaigns", "foo/bar", "%2e%2e", "x\\y"} {
		if _, err := client.Subscriber(t.Context(), id); !errors.Is(err, mailcoach.ErrInvalidIdentifier) {
			t.Errorf("%s: %v", id, err)
		}
	}
	if requests.Load() != 0 {
		t.Fatal("unsafe request reached server")
	}
}

func TestErrorsAreNotSuccessfulEmptyResultsOrRetriedWrites(t *testing.T) {
	for _, status := range []int{301, 400, 401, 403, 404, 422, 429, 500} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			requests := 0
			client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
				requests++
				w.Header().Set("Retry-After", "Wed, 02 Dec 2026 23:59:00 GMT")
				w.Header().Set("Location", "/nested/api/redirected")
				w.WriteHeader(status)
				fmt.Fprint(w, `{"message":"Private subscriber email","errors":{"email":["Invalid address"]}}`)
			})
			err := client.Send(t.Context(), "campaign-id")
			var apiErr *mailcoach.APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != status || apiErr.Errors["email"][0] != "Invalid address" || apiErr.RetryAfter != "Wed, 02 Dec 2026 23:59:00 GMT" || !strings.Contains(string(apiErr.Body), "Private") {
				t.Fatalf("error %#v", err)
			}
			if requests != 1 || strings.Contains(err.Error(), "Private") {
				t.Fatalf("requests %d, error %v", requests, err)
			}
			if subscriber, err := client.FindByEmail(t.Context(), "list", "reader+news@example.com"); err == nil || subscriber != nil {
				t.Fatalf("lookup %v, %v", subscriber, err)
			}
		})
	}
}

func TestQueryOnlyPaginationLinksKeepTheResourcePath(t *testing.T) {
	client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/nested/api/campaigns" {
			t.Errorf("pagination changed resource path to %s", r.URL.Path)
		}
		fmt.Fprintf(w, `{"data":[{"uuid":%q}],"links":{"next":"?page=2","prev":"?page=1"}}`, r.URL.Query().Get("page"))
	})
	first, err := client.Campaigns(t.Context(), mailcoach.ListOptions{})
	if err != nil {
		t.Fatal(err)
	}
	second, err := first.Next(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	previous, err := second.Previous(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if second.Data[0].UUID != "2" || previous.Data[0].UUID != "1" {
		t.Fatalf("next page = %q, previous page = %q", second.Data[0].UUID, previous.Data[0].UUID)
	}
}

func TestMalformedSuccessAndRawRequests(t *testing.T) {
	for _, response := range []string{`not json`, `{}`, `{"data":null}`, `{"data":"wrong"}`} {
		client := newClient(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, response) })
		if _, err := client.Campaign(t.Context(), "id"); err == nil {
			t.Fatalf("accepted resource %s", response)
		}
		if _, err := client.Campaigns(t.Context(), mailcoach.ListOptions{}); err == nil {
			t.Fatalf("accepted page %s", response)
		}
	}
	client := newClient(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "plain text") })
	body, err := client.RequestBytes(t.Context(), http.MethodGet, "custom", nil)
	if err != nil || string(body) != "plain text" {
		t.Fatalf("%s, %v", body, err)
	}
}

func TestCancellationAndTimeout(t *testing.T) {
	var requests atomic.Int32
	client := newClient(t, func(w http.ResponseWriter, r *http.Request) { requests.Add(1) })
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := client.Campaign(ctx, "id"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if requests.Load() != 0 {
		t.Fatal("cancelled request sent")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer server.Close()
	client, err := mailcoach.New("token", server.URL, mailcoach.WithTimeout(20*time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Campaign(t.Context(), "id"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timeout %v", err)
	}
}

func TestWritePayloadsAndSubscriberLookup(t *testing.T) {
	client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/nested/api/email-lists/list/subscribers" {
			if r.URL.Query().Get("filter[email]") != "reader+news&more@example.com" {
				t.Error(r.URL.RawQuery)
			}
			fmt.Fprint(w, `{"data":[]}`)
			return
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Error("expected JSON")
		}
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		var body map[string]any
		if err := json.Unmarshal(data, &body); err != nil {
			t.Error(err)
		}
		switch r.URL.Path {
		case "/nested/api/campaigns/id/send-test":
			if body["email"] != "first@example.com,second@example.com" {
				t.Error(body)
			}
		case "/nested/api/transactional-mails/send":
			if body["store"] != false || body["fake"] != false || body["reply_to"] != nil {
				t.Error(body)
			}
		case "/nested/api/subscribers/id/tags":
			if r.Method != http.MethodDelete || !reflect.DeepEqual(body["tags"], []any{"trial", "old"}) {
				t.Error(body)
			}
		default:
			t.Error(r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	if subscriber, err := client.FindByEmail(t.Context(), "list", "reader+news&more@example.com"); err != nil || subscriber != nil {
		t.Fatalf("%v, %v", subscriber, err)
	}
	if err := client.SendTest(t.Context(), "id", "first@example.com", "second@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := client.SendTransactionMail(t.Context(), mailcoach.Attributes{"store": false, "fake": false, "reply_to": nil}); err != nil {
		t.Fatal(err)
	}
	if err := client.RemoveSubscriberTags(t.Context(), "id", []string{"trial", "old"}); err != nil {
		t.Fatal(err)
	}
}
