---
title: Usage
weight: 3
---

You can use the client directly, or retrieve it with `mailcoachlaravel.From(r)` in a Laravel handler. Pass the handler's request or the job's context to API calls and return errors to your caller.

## Handling pagination

There are several methods, such as `EmailLists`, `Subscribers` and `Campaigns`, that return paginated results. To get the next page of results, call `Next(ctx)` on a result. If there are no more results, it returns `nil`.

Here's how you display the email addresses of every subscriber on a list:

```go
func printSubscribers(ctx context.Context, client *mailcoach.Client) error {
    page, err := client.Subscribers(ctx, "list-uuid", mailcoach.ListOptions{})
    if err != nil {
        return err
    }
    for page != nil {
        for _, subscriber := range page.Data {
            fmt.Println(subscriber.Email)
        }
        page, err = page.Next(ctx)
        if err != nil {
            return err
        }
    }
    return nil
}
```

On paginated results, you can also use:

- `Data` to get the results
- `Next(ctx)` to fetch the next page
- `Previous(ctx)` to fetch the previous page
- `Meta` to read the server's pagination metadata
- `Links.Next` and `Links.Prev` to read the navigation URLs

## Working with email lists

Here's how to get all email lists:

```go
func emailLists(ctx context.Context, client *mailcoach.Client) (*mailcoach.Page[mailcoach.EmailList], error) {
    return client.EmailLists(ctx, mailcoach.ListOptions{})
}
```

You can get a single email list:

```go
func emailList(ctx context.Context, client *mailcoach.Client) (mailcoach.EmailList, error) {
    return client.EmailList(ctx, "list-uuid")
}
```

This is how you can create an email list:

```go
func createList(ctx context.Context, client *mailcoach.Client) (mailcoach.EmailList, error) {
    return client.CreateEmailList(ctx, mailcoach.Attributes{"name": "My new email list"})
}
```

You can read properties such as `list.Name` and `list.UUID`. Take a look at `mailcoach.EmailList` for the available fields.

Resources are data structs in Go. To save changes, pass the changed attributes to the client:

```go
func renameList(ctx context.Context, client *mailcoach.Client, list mailcoach.EmailList) (mailcoach.EmailList, error) {
    return client.UpdateEmailList(ctx, list.UUID, mailcoach.Attributes{"name": "Updated name"})
}
```

You can delete an email list by calling `client.DeleteEmailList(ctx, list.UUID)`.

## Working with subscribers

To get all subscribers of a list, call `Subscribers` with the list UUID:

```go
func subscribers(ctx context.Context, client *mailcoach.Client) (*mailcoach.Page[mailcoach.Subscriber], error) {
    return client.Subscribers(ctx, "list-uuid", mailcoach.ListOptions{})
}
```

Optionally, you can pass filters. Here's how to get subscribers with a Gmail address:

```go
func gmailSubscribers(ctx context.Context, client *mailcoach.Client) (*mailcoach.Page[mailcoach.Subscriber], error) {
    return client.Subscribers(ctx, "list-uuid", mailcoach.ListOptions{
        Filters: map[string]string{"email": "gmail.com"},
    })
}
```

There's also a convenience method to get a subscriber from a list by email:

```go
func findSubscriber(ctx context.Context, client *mailcoach.Client) (*mailcoach.Subscriber, error) {
    return client.FindByEmail(ctx, "list-uuid", "john@example.com")
}
```

It returns `nil` if the subscriber does not exist. Alternatively, use `client.Subscriber(ctx, "subscriber-uuid")` to get a subscriber by UUID.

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

You can read properties such as `subscriber.FirstName` and `subscriber.Email`. Take a look at `mailcoach.Subscriber` for the available fields.

You can update a subscriber by passing the changed attributes to `UpdateSubscriber`:

```go
func renameSubscriber(ctx context.Context, client *mailcoach.Client, subscriber mailcoach.Subscriber) (mailcoach.Subscriber, error) {
    return client.UpdateSubscriber(ctx, subscriber.UUID, mailcoach.Attributes{"first_name": "Updated name"})
}
```

Use `ConfirmSubscriber(ctx, subscriber.UUID)`, `UnsubscribeSubscriber(ctx, subscriber.UUID)` and `DeleteSubscriber(ctx, subscriber.UUID)` to confirm, unsubscribe and delete a subscriber.

## Working with models

Implement `mailcoach.SubscriberModel` on your model, typically your `User` model. Its methods determine the email address, email list and subscriber creation attributes:

```go
type User struct {
    Email string
    FirstName string
}

func (u *User) MailcoachEmail() string {
    return u.Email
}

func (u *User) MailcoachEmailListUUID() string {
    return "list-uuid"
}

func (u *User) MailcoachAttributes() mailcoach.Attributes {
    return mailcoach.Attributes{"first_name": u.FirstName}
}
```

You can then subscribe and tag the model:

```go
func subscribeCustomer(ctx context.Context, client *mailcoach.Client, user *User) error {
    subscription := client.ForModel(user)
    if err := subscription.Subscribe(ctx, nil); err != nil {
        return err
    }
    return subscription.Tag(ctx, []string{"activated", "subscribed"})
}
```

The same helper has `Untag`, `Unsubscribe` and `Resubscribe` methods. Unlike PHP's chainable trait methods, these methods return an error.

`Subscribe` creates a subscriber if missing. Existing subscribers are left unchanged, including their attributes and subscription status. Use `Resubscribe` to explicitly resubscribe an unsubscribed subscriber. It creates a subscriber if missing and leaves active or unconfirmed subscribers unchanged.

`Tag` creates a subscriber if missing, then adds the given tags. It preserves existing tags and subscription status. `Unsubscribe` and `Untag` do nothing if the subscriber is missing. Empty tag slices do nothing.

Every operation accepts an optional trailing list UUID to override the model's list:

```go
func subscribeToOtherList(ctx context.Context, client *mailcoach.Client, user *User) error {
    return client.ForModel(user).Subscribe(ctx, mailcoach.Attributes{"first_name": "Jane"}, "other-list-uuid")
}
```

An override applies only to that call. Explicit attributes replace matching values from `MailcoachAttributes`. The email always comes from `MailcoachEmail`. Return `nil` from `MailcoachAttributes` to send no attributes besides email. Creation follows Mailcoach's confirmation behavior unless you pass an option such as `skip_confirmation`.

Use `subscription.Subscriber(ctx)` to access the SDK subscriber or `nil`. `subscription.IsSubscribed(ctx)` returns false for missing, unconfirmed or unsubscribed subscribers.

All operations run synchronously and can make API requests. Results are not cached and API errors are returned to your application. Blank email addresses or list UUIDs return an error before a request is sent.

Implementing the interface does not register model listeners or sync changes automatically. Changing the model's email does not update the old Mailcoach subscriber's address. No database columns are required.

## Working with campaigns

Here's how to get all campaigns:

```go
func campaigns(ctx context.Context, client *mailcoach.Client) (*mailcoach.Page[mailcoach.Campaign], error) {
    return client.Campaigns(ctx, mailcoach.ListOptions{})
}
```

You can also get a single campaign with `client.Campaign(ctx, "campaign-uuid")`.

This is how you can create a campaign:

```go
func createCampaign(ctx context.Context, client *mailcoach.Client) (mailcoach.Campaign, error) {
    return client.CreateCampaign(ctx, mailcoach.Attributes{
        "name": "My new campaign",
        "subject": "Here is some fantastic content for you",
        "email_list_uuid": "list-uuid",
        "template_uuid": "template-uuid",
        "fields": map[string]any{
            "title": "Content for the title placeholder",
            "content": "# My title",
        },
    })
}
```

The template is optional. If that template has fields, you can pass their values in `fields`. If you use the Markdown editor, Mailcoach handles the passed Markdown.

You can read properties such as `campaign.Name` and `campaign.Subject`. Take a look at `mailcoach.Campaign` for the available fields. Update a campaign with `client.UpdateCampaign(ctx, campaign.UUID, attributes)`.

A test mail is sent when calling `SendTest`:

```go
func sendCampaignTest(ctx context.Context, client *mailcoach.Client, campaign mailcoach.Campaign) error {
    return client.SendTest(ctx, campaign.UUID, "john@example.com", "jane@example.com")
}
```

The campaign is sent to all subscribers of your list by calling `client.Send(ctx, campaign.UUID)`. A campaign can be deleted with `client.DeleteCampaign(ctx, campaign.UUID)`.
