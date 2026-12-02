package mailcoach_test

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"testing"

	"github.com/spatie/laravel-mailcoach-sdk-go"
)

type customer struct {
	ContactEmail string
	List         string
	Attributes   mailcoach.Attributes
}

func (m *customer) MailcoachEmail() string                    { return m.ContactEmail }
func (m *customer) MailcoachEmailListUUID() string            { return m.List }
func (m *customer) MailcoachAttributes() mailcoach.Attributes { return m.Attributes }

func TestCustomModelCreatesWithMergedAttributesAndCallScopedList(t *testing.T) {
	model := &customer{ContactEmail: "custom+news@example.com", List: "default-list", Attributes: mailcoach.Attributes{
		"first_name": "Model", "last_name": "Customer", "extra_attributes": map[string]any{"plan": "trial"}, "email": "ignored@example.com",
	}}
	var lookups []string
	created := false
	client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			lookups = append(lookups, r.URL.Path)
			if r.URL.Query().Get("filter[email]") != model.ContactEmail {
				t.Error(r.URL.RawQuery)
			}
			fmt.Fprint(w, `{"data":[]}`)
			return
		}
		if r.Method != http.MethodPost || r.URL.Path != "/nested/api/email-lists/override-list/subscribers" {
			t.Error(r.Method, r.URL.Path)
		}
		var payload mailcoach.Attributes
		if err := json.UnmarshalRead(r.Body, &payload); err != nil {
			t.Error(err)
		}
		want := mailcoach.Attributes{"first_name": "Explicit", "last_name": "Customer", "email": model.ContactEmail, "extra_attributes": map[string]any{"plan": "trial"}, "skip_confirmation": false}
		if !reflect.DeepEqual(payload, want) {
			t.Errorf("payload %v, want %v", payload, want)
		}
		created = true
		fmt.Fprint(w, `{"data":{"uuid":"new","email":"custom+news@example.com","subscribed_at":null,"unsubscribed_at":null}}`)
	})
	subscription := client.ForModel(model)
	err := subscription.Subscribe(t.Context(), mailcoach.Attributes{"first_name": "Explicit", "email": "also-ignored@example.com", "skip_confirmation": false}, "override-list")
	if err != nil {
		t.Fatal(err)
	}
	if model.Attributes["first_name"] != "Model" || model.Attributes["email"] != "ignored@example.com" {
		t.Fatal("mutated model attributes")
	}
	model.ContactEmail = "changed@example.com"
	if _, err := subscription.Subscriber(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !created || !reflect.DeepEqual(lookups, []string{"/nested/api/email-lists/override-list/subscribers", "/nested/api/email-lists/default-list/subscribers"}) {
		t.Fatalf("lookups %v, created %v", lookups, created)
	}
}

func TestModelSubscriptionStateTransitions(t *testing.T) {
	for _, state := range []string{"missing", "unconfirmed", "active", "unsubscribed"} {
		for _, operation := range []string{"subscribe", "resubscribe", "unsubscribe", "tag", "untag", "status"} {
			t.Run(state+"/"+operation, func(t *testing.T) {
				var writes []string
				client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
					if r.Method == http.MethodGet {
						if state == "missing" {
							fmt.Fprint(w, `{"data":[]}`)
							return
						}
						subscribed, unsubscribed := "null", "null"
						if state == "active" || state == "unsubscribed" {
							subscribed = `"2026-09-08T10:00:00Z"`
						}
						if state == "unsubscribed" {
							unsubscribed = `"2026-09-08T11:00:00Z"`
						}
						fmt.Fprintf(w, `{"data":[{"uuid":"existing","subscribed_at":%s,"unsubscribed_at":%s,"tags":["keep-me"]}]}`, subscribed, unsubscribed)
						return
					}
					writes = append(writes, r.Method+" "+r.URL.Path)
					if r.URL.Path == "/nested/api/email-lists/list/subscribers" {
						var attrs mailcoach.Attributes
						if err := json.UnmarshalRead(r.Body, &attrs); err != nil {
							t.Error(err)
						}
						if _, ok := attrs["skip_confirmation"]; ok {
							t.Error("bypassed confirmation by default")
						}
						fmt.Fprint(w, `{"data":{"uuid":"created","subscribed_at":null,"unsubscribed_at":null}}`)
						return
					}
					if operation == "tag" || operation == "untag" {
						var attrs mailcoach.Attributes
						if err := json.UnmarshalRead(r.Body, &attrs); err != nil {
							t.Error(err)
						}
						if !reflect.DeepEqual(attrs, mailcoach.Attributes{"tags": []any{"customer"}}) {
							t.Error(attrs)
						}
					}
					w.WriteHeader(http.StatusNoContent)
				})
				subscription := client.ForModel(&customer{ContactEmail: "reader@example.com", List: "list"})
				var err error
				switch operation {
				case "subscribe":
					err = subscription.Subscribe(t.Context(), mailcoach.Attributes{"first_name": "Ignored for existing"})
				case "resubscribe":
					err = subscription.Resubscribe(t.Context())
				case "unsubscribe":
					err = subscription.Unsubscribe(t.Context())
				case "tag":
					err = subscription.Tag(t.Context(), []string{"customer"})
				case "untag":
					err = subscription.Untag(t.Context(), []string{"customer"})
				case "status":
					var active bool
					active, err = subscription.IsSubscribed(t.Context())
					if active != (state == "active") {
						t.Errorf("active %v for %s", active, state)
					}
				}
				if err != nil {
					t.Fatal(err)
				}
				var want []string
				uuid := "existing"
				if state == "missing" {
					uuid = "created"
				}
				if state == "missing" && (operation == "subscribe" || operation == "resubscribe" || operation == "tag") {
					want = append(want, "POST /nested/api/email-lists/list/subscribers")
				}
				switch {
				case operation == "resubscribe" && state == "unsubscribed":
					want = append(want, "POST /nested/api/subscribers/existing/resubscribe")
				case operation == "unsubscribe" && state != "missing":
					want = append(want, "POST /nested/api/subscribers/existing/unsubscribe")
				case operation == "tag":
					want = append(want, "POST /nested/api/subscribers/"+uuid+"/tags")
				case operation == "untag" && state != "missing":
					want = append(want, "DELETE /nested/api/subscribers/existing/tags")
				}
				if !reflect.DeepEqual(writes, want) {
					t.Fatalf("writes %v, want %v", writes, want)
				}
			})
		}
	}
}

func TestModelNoOpsValidationAndErrors(t *testing.T) {
	requests := 0
	client := newClient(t, func(w http.ResponseWriter, r *http.Request) { requests++; w.WriteHeader(http.StatusUnauthorized) })
	model := &customer{ContactEmail: " ", List: "list"}
	subscription := client.ForModel(model)
	if err := subscription.Tag(t.Context(), nil); err != nil {
		t.Fatal(err)
	}
	if err := subscription.Untag(t.Context(), []string{}); err != nil {
		t.Fatal(err)
	}
	if err := subscription.Subscribe(t.Context(), nil); !errors.Is(err, mailcoach.ErrMissingEmail) {
		t.Fatal(err)
	}
	model.ContactEmail, model.List = "reader@example.com", " "
	if err := subscription.Resubscribe(t.Context()); !errors.Is(err, mailcoach.ErrMissingEmailList) {
		t.Fatal(err)
	}
	if requests != 0 {
		t.Fatal("invalid model caused request")
	}
	if err := subscription.Subscribe(t.Context(), nil, "list"); err == nil {
		t.Fatal("swallowed authentication error")
	}
	if requests != 1 {
		t.Fatal("created a subscriber after failed lookup")
	}
}
