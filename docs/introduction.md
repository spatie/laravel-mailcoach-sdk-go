---
title: Introduction
weight: 1
---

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

Creating a campaign does not send it to the list. Call `client.Send(ctx, campaign.UUID)` when you are ready to send it.

The package makes it easy to work with paginated resources. Call `page.Next(ctx)` to get the next page. See [handling pagination](usage.md#handling-pagination) for an example that lists all subscribers.

Start with [installation and setup](installation-and-setup.md), then read [usage](usage.md).
