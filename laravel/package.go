// Package laravel registers the Mailcoach SDK with a Laravel Go application.
package laravel

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/spatie/laravel-mailcoach-sdk-go"
	framework "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Config callbacks run after environment defaults. Client replaces the complete
// service. HTTPClient replaces the native Laravel transport when Client is nil.
type Config struct {
	APIToken   string
	Endpoint   string
	Timeout    time.Duration
	Client     *mailcoach.Client
	HTTPClient *http.Client
}

type Package struct{ configure []func(*Config) }

func New(configure ...func(*Config)) *Package { return &Package{configure: configure} }

// Register creates application-scoped state and may be called repeatedly.
func (p *Package) Register(app *framework.Registrar) error {
	cfg := Config{
		APIToken: app.Env().String("MAILCOACH_API_TOKEN", ""),
		Endpoint: app.Env().String("MAILCOACH_API_ENDPOINT", ""),
		Timeout:  30 * time.Second,
	}
	for _, change := range p.configure {
		change(&cfg)
	}
	client := cfg.Client
	if client == nil {
		httpClient := cfg.HTTPClient
		if httpClient == nil {
			httpClient = &http.Client{Transport: nativeTransport{}, Timeout: cfg.Timeout}
		}
		var err error
		client, err = mailcoach.New(cfg.APIToken, cfg.Endpoint,
			mailcoach.WithHTTPClient(httpClient), mailcoach.WithTimeout(cfg.Timeout))
		if err != nil {
			return err
		}
	}
	app.Services(client)
	return nil
}

// From returns the SDK client in the request, job or command's application.
func From(ctx context.Context) *mailcoach.Client { return framework.ServicesOf[*mailcoach.Client](ctx) }

// nativeTransport keeps the core independent while using the application's
// HTTP fakes, tracing and connection pool. Writes always get one attempt.
type nativeTransport struct{}

func (nativeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	c := httpclient.Timeout(0).TotalTimeout(0).Retry(0).
		CheckRedirect(func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse })
	for name, values := range req.Header {
		for _, value := range values {
			c = c.Header(name, value)
		}
	}
	if req.Body != nil {
		data, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		if err := req.Body.Close(); err != nil {
			return nil, err
		}
		c = c.Body(data, req.Header.Get("Content-Type"))
	}
	res, err := c.Send(req.Context(), req.Method, req.URL.String())
	if err != nil {
		var statusError *httpclient.StatusError
		if !errors.As(err, &statusError) {
			return nil, err
		}
		res = statusError.Response
	}
	return &http.Response{
		StatusCode:    res.Status,
		Header:        res.Header,
		Body:          io.NopCloser(bytes.NewReader(res.Body)),
		ContentLength: int64(len(res.Body)),
		Request:       req,
	}, nil
}

var _ framework.Package = (*Package)(nil)
