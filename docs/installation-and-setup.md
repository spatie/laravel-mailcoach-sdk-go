---
title: Installation and setup
weight: 2
---

Requires Go 1.27 or newer. You can install the package with:

```sh
go get github.com/spatie/laravel-mailcoach-sdk-go@v0.1.1
```

You'll find both the API token and endpoint on Mailcoach's API tokens screen in the Mailcoach settings.

## Plain Go

```go
import "github.com/spatie/laravel-mailcoach-sdk-go"

func newClient(apiToken, endpoint string) (*mailcoach.Client, error) {
    return mailcoach.New(apiToken, endpoint)
}
```

The endpoint may be the installation URL or its `/api` URL, including a self-hosted subdirectory. It must be HTTP or HTTPS, without embedded credentials, a query or fragment. The client normalizes it to a trailing `/api/`. No request is made at construction.

Use `mailcoach.WithTimeout(45*time.Second)` to change the total timeout. Zero and negative timeouts are rejected. Use `mailcoach.WithHTTPClient(httpClient)` to inject a custom transport or connection pool. The HTTP client is copied, must have a positive timeout, and its redirect policy is replaced with a no-redirect policy. Set `WithTimeout` after `WithHTTPClient` to override the supplied timeout.

The core imports only the standard library. Plain Go applications do not compile or import Laravel.

## Laravel Go

Requires `go.laravel.com v0.1.0`. Add the integration explicitly in `bootstrap/app.go`:

```go
import (
    mailcoachlaravel "github.com/spatie/laravel-mailcoach-sdk-go/laravel"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{mailcoachlaravel.New()},
    }
}
```

In your `.env` file add:

```dotenv
MAILCOACH_API_TOKEN=your-api-token
MAILCOACH_API_ENDPOINT=https://your-installation.example/api
```

No config publishing, database columns or migrations are required. Installing the module alone does not activate the integration. Missing credentials stop application startup, rather than failing on the first API call.

Configuration callbacks run after environment defaults:

```go
mailcoachlaravel.New(func(cfg *mailcoachlaravel.Config) {
    cfg.APIToken = token
    cfg.Endpoint = endpoint
    cfg.Timeout = 45 * time.Second
})
```

The default transport uses the application's HTTP client, including its fakes and tracing. API errors have the same `mailcoach.APIError` type in plain Go and Laravel. Set `cfg.HTTPClient` to use a standard HTTP client instead. `cfg.Timeout` controls the final timeout in either case.

To replace the entire service, provide an already configured client:

```go
mailcoachlaravel.New(func(cfg *mailcoachlaravel.Config) {
    cfg.Client = customClient
})
```

`cfg.Client` takes precedence over all other settings. Retrieve it with `mailcoachlaravel.From(r)` in a handler, or `mailcoachlaravel.From(ctx)` in a job, listener or command. Configuration belongs to the application, so isolated test applications do not share it.

Laravel Go v0.1.0 returns the first matching registered service. Registering another client later is not a reliable override. Use `cfg.Client` instead.
