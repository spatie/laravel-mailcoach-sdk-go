# Work with the Mailcoach API from Go and Laravel Go

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-mailcoach-sdk-go?style=flat-square)](https://github.com/spatie/laravel-mailcoach-sdk-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-mailcoach-sdk-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-mailcoach-sdk-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-mailcoach-sdk-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-mailcoach-sdk-go)

This package contains the Go SDK to work with [Mailcoach](https://mailcoach.app). Both self-hosted Mailcoach (v6 and up) and Mailcoach Cloud are supported. You can manage email lists, subscribers, campaigns, templates, automation mails and transactional mails.

The core uses Go's standard HTTP client. The optional `laravel` subpackage registers it with Laravel Go and uses the application's HTTP fakes and tracing.

```go
func sendTest(ctx context.Context, client *mailcoach.Client) error {
    campaign, err := client.CreateCampaign(ctx, mailcoach.Attributes{
        "email_list_uuid": "list-uuid",
        "name": "My new campaign",
        "fields": map[string]any{
            "title": "The title on top of the newsletter",
            "content": "# Welcome to my newsletter",
        },
    })
    if err != nil {
        return err
    }
    return client.SendTest(ctx, campaign.UUID, "john@example.com")
}
```

Creating a campaign does not send it. Call `client.Send(ctx, campaign.UUID)` explicitly when it is ready.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-mailcoach-sdk-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-mailcoach-sdk-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer:

```sh
go get github.com/spatie/laravel-mailcoach-sdk-go@v0.1.1
```

For a plain Go application, import `github.com/spatie/laravel-mailcoach-sdk-go` and call `mailcoach.New(token, endpoint)`. You'll find both the API token and endpoint on Mailcoach's API tokens screen in the Mailcoach settings.

For Laravel Go, install the integration explicitly in `bootstrap/app.go`:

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

The integration requires `go.laravel.com v0.1.0`. Set `MAILCOACH_API_TOKEN` and `MAILCOACH_API_ENDPOINT` in the application's environment. No config publishing or migrations are required. Configuration callbacks override environment defaults. Use `cfg.Client` to replace the entire service.

## Usage

Use the client directly, or retrieve it with `mailcoachlaravel.From(r)` in a Laravel handler. In a job or listener, pass its `context.Context` instead.

### Handling pagination

`EmailLists`, `Subscribers` and `Campaigns` return typed pages. Call `Next(ctx)` or `Previous(ctx)` to follow the server's navigation links. Query-only links such as `?page=2` keep the current resource path. A missing link returns `nil`. Each request can return an error.

### Working with email lists

Use `EmailLists`, `EmailList`, `CreateEmailList`, `UpdateEmailList` and `DeleteEmailList`. List settings and unknown server fields remain available in the returned value.

### Working with subscribers

Use `Subscribers`, `Subscriber`, `FindByEmail`, `CreateSubscriber`, `UpdateSubscriber` and `DeleteSubscriber`. Confirmation, resubscription, unsubscription and tag methods are explicit. Creation respects the server's confirmation defaults.

### Working with models

Implement `SubscriberModel` on your own model, then call `client.ForModel(user).Subscribe(ctx, attributes)`. The model supplies its email, list and creation attributes. `Tag`, `Untag`, `Unsubscribe`, `Resubscribe`, `Subscriber` and `IsSubscribed` preserve the PHP trait's behavior. No listeners or automatic syncing are installed.

### Working with campaigns

Use `Campaigns`, `Campaign`, `CreateCampaign`, `UpdateCampaign`, `DeleteCampaign`, `SendTest` and `Send`. Reports expose typed pages of opens, clicks, bounces and unsubscribes.

Resources are data structs, not active records. Update through the client with only the attributes you intend to change. All I/O takes a context and returns an error. `APIError` retains HTTP status, validation errors, response body and `Retry-After`. Requests have a 30-second default timeout, do not follow redirects and do not automatically retry API rejections or sends.

See the [documentation](https://spatie.be/docs/laravel-mailcoach-sdk-go/v1/introduction).

## Testing

```sh
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-mailcoach-sdk-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
