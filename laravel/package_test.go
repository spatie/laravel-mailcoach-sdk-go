package laravel_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/spatie/laravel-mailcoach-sdk-go"
	sdk "github.com/spatie/laravel-mailcoach-sdk-go/laravel"
	framework "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func newApp(t testing.TB, pkg framework.Package, env map[string]string) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, framework.Options{
		Packages: []framework.Package{pkg},
		Routes: framework.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			route.Get("/campaign", func(r *web.Request) *web.Response {
				campaign, err := sdk.From(r).CreateCampaign(r, mailcoach.Attributes{"name": "From Laravel", "store": false})
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(campaign.Name)
			})
		}},
	}, laraveltest.Env(env))
}

func TestNativeTransportUsesApplicationFakesAndConfiguration(t *testing.T) {
	app := newApp(t, sdk.New(func(cfg *sdk.Config) { cfg.APIToken = "code-token" }), map[string]string{
		"MAILCOACH_API_TOKEN": "environment-token", "MAILCOACH_API_ENDPOINT": "https://mailcoach.example/nested/api",
	})
	fake := httpclienttest.New(app).PreventStrayRequests().Respond("mailcoach.example/nested/api/campaigns", httpclienttest.JSON(map[string]any{
		"data": map[string]any{"uuid": "campaign", "name": "Fake campaign"},
	}))
	app.Get("/campaign").AssertOK().AssertSee("Fake campaign")
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodPost && req.Header.Get("Authorization") == "Bearer code-token" && strings.Contains(string(req.Body), `"store":false`)
	})
	fake.AssertSentCount(1)
}

func TestNativeTransportKeepsFullAPIErrorAndDoesNotRetry(t *testing.T) {
	for _, status := range []int{302, 401, 422, 429, 500} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			app := newApp(t, sdk.New(), map[string]string{"MAILCOACH_API_TOKEN": "token", "MAILCOACH_API_ENDPOINT": "https://mailcoach.example"})
			body := strings.Repeat("private", 2000)
			fake := httpclienttest.New(app).PreventStrayRequests().Respond("mailcoach.example/api/*", httpclienttest.Text(body).WithStatus(status).WithHeader("Retry-After", "17").WithHeader("Location", "https://elsewhere.example/api"))
			err := sdk.From(app.Context()).Send(app.Context(), "campaign")
			var apiErr *mailcoach.APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != status || string(apiErr.Body) != body || apiErr.RetryAfter != "17" {
				t.Fatalf("%#v", err)
			}
			fake.AssertSentCount(1)
		})
	}
}

func TestServiceReplacementAndRepeatedRegistrationAreApplicationScoped(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer replacement" {
			t.Error("replacement was not used")
		}
		fmt.Fprint(w, `{"data":{"uuid":"replacement","name":"Replacement service"}}`)
	}))
	defer server.Close()
	replacement, err := mailcoach.New("replacement", server.URL)
	if err != nil {
		t.Fatal(err)
	}
	app := newApp(t, sdk.New(func(cfg *sdk.Config) { cfg.Client = replacement }), nil)
	app.Get("/campaign").AssertOK().AssertSee("Replacement service")
	pkg := sdk.New()
	first := newApp(t, pkg, map[string]string{"MAILCOACH_API_TOKEN": "first", "MAILCOACH_API_ENDPOINT": "https://first.example"})
	second := newApp(t, pkg, map[string]string{"MAILCOACH_API_TOKEN": "second", "MAILCOACH_API_ENDPOINT": "https://second.example"})
	httpclienttest.New(first).PreventStrayRequests().Respond("first.example/api/*", httpclienttest.JSON(map[string]any{"data": map[string]any{"name": "First"}}))
	httpclienttest.New(second).PreventStrayRequests().Respond("second.example/api/*", httpclienttest.JSON(map[string]any{"data": map[string]any{"name": "Second"}}))
	first.Get("/campaign").AssertOK().AssertSee("First")
	second.Get("/campaign").AssertOK().AssertSee("Second")
}

func TestInvalidConfigurationStopsStartup(t *testing.T) {
	for _, test := range []struct {
		env  map[string]string
		want error
	}{
		{map[string]string{}, mailcoach.ErrMissingToken},
		{map[string]string{"MAILCOACH_API_TOKEN": "token"}, mailcoach.ErrInvalidEndpoint},
	} {
		_, err := framework.New(framework.Options{Config: laraveltest.Config(), Env: config.NewEnv(test.env), Packages: []framework.Package{sdk.New()}})
		if !errors.Is(err, test.want) {
			t.Fatalf("got %v, want %v", err, test.want)
		}
	}
}
