---
title: Introduction
weight: 1
---

This package contains the Go SDK to work with [Mailcoach](https://mailcoach.app). Both self-hosted Mailcoach (v6 and up) and Mailcoach Cloud are supported. Using this package you can manage email lists, subscribers and campaigns.

It also supports templates, automation mails, transactional mails and campaign reports. The core works in any Go application. An optional subpackage registers it with Laravel Go and uses the application's HTTP fakes and tracing.

Here is how to create a campaign:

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

Start with [installation and setup](installation-and-setup.md), then read [usage](usage.md).
