---
title: Installation and setup
weight: 2
---

## Upgrading to v0.1.4

Upgrade Laravel Go to v0.7.0 with this integration. Apply the [v0.6 and v0.7 migration steps](https://github.com/laravel/go-framework/blob/v0.7.0/docs/upgrade.md) in order. Check inferred table and resource parameter names, custom commands and jobs, and decimal comparisons before deploying. The standalone client's API is unchanged.

Requires Go 1.27 or newer. You can install the package with Go:

```sh
go get github.com/spatie/laravel-mailcoach-sdk-go@v0.1.4
```

Add the integration to `laravel.Options.Packages` in `bootstrap/app.go`:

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

The integration requires Laravel Go `go.laravel.com v0.7.0`. There is no config publishing step. In your `.env` file, add:

```dotenv
MAILCOACH_API_TOKEN=your-api-token
MAILCOACH_API_ENDPOINT=https://your-installation.example/api
```

You'll find both the API token and endpoint on Mailcoach's API tokens screen in the Mailcoach settings.

For a plain Go application, create the client directly:

```go
func newClient(apiToken, endpoint string) (*mailcoach.Client, error) {
    return mailcoach.New(apiToken, endpoint)
}
```

Import `mailcoach` from `github.com/spatie/laravel-mailcoach-sdk-go`. The endpoint can be your installation URL or its `/api` URL.

To change the default 30-second timeout, pass `mailcoach.WithTimeout` to `mailcoach.New`. For Laravel Go, set `cfg.Timeout` in the callback passed to `mailcoachlaravel.New`. Callbacks override environment defaults. Set `cfg.Client` if you want to supply your own SDK client.
