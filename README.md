# Work with the Mailcoach API from Go and Laravel Go

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-mailcoach-sdk-go?style=flat-square)](https://github.com/spatie/laravel-mailcoach-sdk-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-mailcoach-sdk-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-mailcoach-sdk-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-mailcoach-sdk-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-mailcoach-sdk-go)

This package contains the Go SDK to work with [Mailcoach](https://mailcoach.app). Both self-hosted Mailcoach (v6 and up) and Mailcoach Cloud are supported. Using this package you can manage email lists, subscribers and campaigns.

Here are a few examples:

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

The package makes it easy to work with paginated resources. Call `page.Next(ctx)` to get the next page. See [handling pagination](docs/usage.md#handling-pagination) for an example that lists all subscribers.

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

The integration requires `go.laravel.com v0.1.0`. Add `MAILCOACH_API_TOKEN` and `MAILCOACH_API_ENDPOINT` to your `.env` file. You'll find both on Mailcoach's API tokens screen in the Mailcoach settings.

## Usage

Use the client directly, or retrieve it with `mailcoachlaravel.From(r)` in a Laravel handler. In a job or listener, pass its `context.Context` instead.

### Handling pagination

Methods such as `EmailLists`, `Subscribers` and `Campaigns` return paginated results. Call `Next(ctx)` to get the next page, or `Previous(ctx)` for the previous page. If there are no more results, the method returns `nil`.

### Working with email lists

Here's how to get all email lists:

```go
func emailLists(ctx context.Context, client *mailcoach.Client) (*mailcoach.Page[mailcoach.EmailList], error) {
    return client.EmailLists(ctx, mailcoach.ListOptions{})
}
```

You can also get a single list, create one, update it or delete it. See [working with email lists](docs/usage.md#working-with-email-lists).

### Working with subscribers

This is how you can create a subscriber:

```go
func createSubscriber(ctx context.Context, client *mailcoach.Client) (mailcoach.Subscriber, error) {
    return client.CreateSubscriber(ctx, "list-uuid", mailcoach.Attributes{
        "email": "john@example.com",
        "first_name": "John",
        "last_name": "Doe",
        "tags": []string{"Newsletter"},
    })
}
```

See [working with subscribers](docs/usage.md#working-with-subscribers) for listing, finding, updating and unsubscribing subscribers.

### Working with models

Implement `SubscriberModel` on your model to choose its email, list and creation attributes. You can then subscribe and tag it:

```go
func subscribeCustomer(ctx context.Context, client *mailcoach.Client, user mailcoach.SubscriberModel) error {
    subscription := client.ForModel(user)
    if err := subscription.Subscribe(ctx, nil); err != nil {
        return err
    }
    return subscription.Tag(ctx, []string{"activated", "subscribed"})
}
```

The helper also has `Untag`, `Unsubscribe`, `Resubscribe`, `Subscriber` and `IsSubscribed` methods. See [working with models](docs/usage.md#working-with-models).

### Working with campaigns

You can list campaigns, create and update them, send tests and send a campaign to its subscribers. See [working with campaigns](docs/usage.md#working-with-campaigns).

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
