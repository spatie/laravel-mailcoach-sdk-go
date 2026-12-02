---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Format code with `gofmt -w .`.

The suite uses synthetic HTTP responses, never a production Mailcoach account. It covers endpoint methods and payloads, pagination, error responses, cancellation, timeouts, unsafe URLs, custom model attributes and subscription state transitions.

## Plain Go

Use `httptest.NewServer` for integration tests or inject an `http.Client` with a custom `http.RoundTripper` using `mailcoach.WithHTTPClient`. Include a positive timeout on a supplied client, or pass `WithTimeout` after it. No global fake is installed, so separate clients remain independent.

The executable example beside the package runs a complete subscriber creation against a local HTTP server.

## Laravel Go

Create an isolated application with `laraveltest.New`, registering `mailcoachlaravel.New()` in its `Packages`. Keep Laravel's test defaults and use `laraveltest.Env` to add SDK credentials. Do not replace the entire testing environment.

```go
fake := httpclienttest.New(app).PreventStrayRequests().Respond(
    "mailcoach.example/api/campaigns",
    httpclienttest.JSON(map[string]any{
        "data": map[string]any{"uuid": "campaign-uuid", "name": "My campaign"},
    }),
)

app.Get("/campaign").AssertOK().AssertSee("My campaign")
fake.AssertSentCount(1)
```

The host route retrieves `mailcoachlaravel.From(r)` and calls the SDK with `r` as context. A plain `context.Background()` does not carry the Laravel application. Install one HTTP fake per test application before making requests. Tests verify full client replacement through a routed request and reuse the same package registration across isolated apps.
