package mailcoach

import (
	"context"
	"net/http"
	"strings"
)

func (c *Client) EmailLists(ctx context.Context, options ListOptions) (*Page[EmailList], error) {
	return list[EmailList](ctx, c, options, "email-lists")
}
func (c *Client) EmailList(ctx context.Context, uuid string) (EmailList, error) {
	return resource[EmailList](ctx, c, http.MethodGet, nil, "email-lists", uuid)
}
func (c *Client) CreateEmailList(ctx context.Context, attributes any) (EmailList, error) {
	return resource[EmailList](ctx, c, http.MethodPost, attributes, "email-lists")
}
func (c *Client) UpdateEmailList(ctx context.Context, uuid string, attributes any) (EmailList, error) {
	return resource[EmailList](ctx, c, http.MethodPut, attributes, "email-lists", uuid)
}
func (c *Client) DeleteEmailList(ctx context.Context, uuid string) error {
	return c.action(ctx, http.MethodDelete, nil, "email-lists", uuid)
}
func (c *Client) AddTagToEmailList(ctx context.Context, uuid string, attributes any) (Tag, error) {
	return resource[Tag](ctx, c, http.MethodPost, attributes, "email-lists", uuid, "tags")
}
func (c *Client) UpdateTagOnEmailList(ctx context.Context, listUUID, tagUUID string, attributes any) (Tag, error) {
	return resource[Tag](ctx, c, http.MethodPut, attributes, "email-lists", listUUID, "tags", tagUUID)
}
func (c *Client) DeleteTagFromEmailList(ctx context.Context, listUUID, tagUUID string) error {
	return c.action(ctx, http.MethodDelete, nil, "email-lists", listUUID, "tags", tagUUID)
}
func (c *Client) UnsubscribeEmail(ctx context.Context, listUUID, email string) error {
	return c.action(ctx, http.MethodPost, Attributes{"email": email}, "email-lists", listUUID, "unsubscribe")
}

func (c *Client) Subscribers(ctx context.Context, listUUID string, options ListOptions) (*Page[Subscriber], error) {
	return list[Subscriber](ctx, c, options, "email-lists", listUUID, "subscribers")
}

// FindByEmail returns nil only for an empty successful result, not an API error.
func (c *Client) FindByEmail(ctx context.Context, listUUID, email string) (*Subscriber, error) {
	page, err := c.Subscribers(ctx, listUUID, ListOptions{Filters: map[string]string{"email": email}})
	if err != nil {
		return nil, err
	}
	if len(page.Data) == 0 {
		return nil, nil
	}
	return &page.Data[0], nil
}
func (c *Client) Subscriber(ctx context.Context, uuid string) (Subscriber, error) {
	return resource[Subscriber](ctx, c, http.MethodGet, nil, "subscribers", uuid)
}
func (c *Client) CreateSubscriber(ctx context.Context, listUUID string, attributes any) (Subscriber, error) {
	return resource[Subscriber](ctx, c, http.MethodPost, attributes, "email-lists", listUUID, "subscribers")
}
func (c *Client) UpdateSubscriber(ctx context.Context, uuid string, attributes any) (Subscriber, error) {
	return resource[Subscriber](ctx, c, http.MethodPatch, attributes, "subscribers", uuid)
}
func (c *Client) DeleteSubscriber(ctx context.Context, uuid string) error {
	return c.action(ctx, http.MethodDelete, nil, "subscribers", uuid)
}
func (c *Client) ConfirmSubscriber(ctx context.Context, uuid string) error {
	return c.action(ctx, http.MethodPost, nil, "subscribers", uuid, "confirm")
}
func (c *Client) ResendConfirmation(ctx context.Context, uuid string) error {
	return c.action(ctx, http.MethodPost, nil, "subscribers", uuid, "resend-confirmation")
}
func (c *Client) UnsubscribeSubscriber(ctx context.Context, uuid string) error {
	return c.action(ctx, http.MethodPost, nil, "subscribers", uuid, "unsubscribe")
}
func (c *Client) ResubscribeSubscriber(ctx context.Context, uuid string) error {
	return c.action(ctx, http.MethodPost, nil, "subscribers", uuid, "resubscribe")
}
func (c *Client) AddSubscriberTags(ctx context.Context, uuid string, tags []string) error {
	return c.action(ctx, http.MethodPost, Attributes{"tags": tags}, "subscribers", uuid, "tags")
}
func (c *Client) RemoveSubscriberTags(ctx context.Context, uuid string, tags []string) error {
	return c.action(ctx, http.MethodDelete, Attributes{"tags": tags}, "subscribers", uuid, "tags")
}

func (c *Client) Campaigns(ctx context.Context, options ListOptions) (*Page[Campaign], error) {
	return list[Campaign](ctx, c, options, "campaigns")
}
func (c *Client) Campaign(ctx context.Context, uuid string) (Campaign, error) {
	return resource[Campaign](ctx, c, http.MethodGet, nil, "campaigns", uuid)
}
func (c *Client) CreateCampaign(ctx context.Context, attributes any) (Campaign, error) {
	return resource[Campaign](ctx, c, http.MethodPost, attributes, "campaigns")
}
func (c *Client) UpdateCampaign(ctx context.Context, uuid string, attributes any) (Campaign, error) {
	return resource[Campaign](ctx, c, http.MethodPut, attributes, "campaigns", uuid)
}
func (c *Client) DeleteCampaign(ctx context.Context, uuid string) error {
	return c.action(ctx, http.MethodDelete, nil, "campaigns", uuid)
}
func (c *Client) SendTest(ctx context.Context, uuid string, emails ...string) error {
	return c.action(ctx, http.MethodPost, Attributes{"email": strings.Join(emails, ",")}, "campaigns", uuid, "send-test")
}

// Send sends the campaign to its audience. A timeout leaves the outcome unknown.
func (c *Client) Send(ctx context.Context, uuid string) error {
	return c.action(ctx, http.MethodPost, nil, "campaigns", uuid, "send")
}
func (c *Client) CampaignOpens(ctx context.Context, uuid string, options ListOptions) (*Page[CampaignOpen], error) {
	return list[CampaignOpen](ctx, c, options, "campaigns", uuid, "opens")
}
func (c *Client) CampaignClicks(ctx context.Context, uuid string, options ListOptions) (*Page[CampaignClick], error) {
	return list[CampaignClick](ctx, c, options, "campaigns", uuid, "clicks")
}
func (c *Client) CampaignBounces(ctx context.Context, uuid string, options ListOptions) (*Page[CampaignBounce], error) {
	return list[CampaignBounce](ctx, c, options, "campaigns", uuid, "bounces")
}
func (c *Client) CampaignUnsubscribes(ctx context.Context, uuid string, options ListOptions) (*Page[CampaignUnsubscribe], error) {
	return list[CampaignUnsubscribe](ctx, c, options, "campaigns", uuid, "unsubscribes")
}

func (c *Client) Templates(ctx context.Context, options ListOptions) (*Page[Template], error) {
	return list[Template](ctx, c, options, "templates")
}
func (c *Client) Template(ctx context.Context, uuid string) (Template, error) {
	return resource[Template](ctx, c, http.MethodGet, nil, "templates", uuid)
}
func (c *Client) CreateTemplate(ctx context.Context, attributes any) (Template, error) {
	return resource[Template](ctx, c, http.MethodPost, attributes, "templates")
}
func (c *Client) UpdateTemplate(ctx context.Context, uuid string, attributes any) (Template, error) {
	return resource[Template](ctx, c, http.MethodPut, attributes, "templates", uuid)
}
func (c *Client) DeleteTemplate(ctx context.Context, uuid string) error {
	return c.action(ctx, http.MethodDelete, nil, "templates", uuid)
}

func (c *Client) AutomationMails(ctx context.Context, options ListOptions) (*Page[AutomationMail], error) {
	return list[AutomationMail](ctx, c, options, "automation-mails")
}
func (c *Client) AutomationMail(ctx context.Context, uuid string) (AutomationMail, error) {
	return resource[AutomationMail](ctx, c, http.MethodGet, nil, "automation-mails", uuid)
}
func (c *Client) CreateAutomationMail(ctx context.Context, attributes any) (AutomationMail, error) {
	return resource[AutomationMail](ctx, c, http.MethodPost, attributes, "automation-mails")
}
func (c *Client) UpdateAutomationMail(ctx context.Context, uuid string, attributes any) (AutomationMail, error) {
	return resource[AutomationMail](ctx, c, http.MethodPut, attributes, "automation-mails", uuid)
}
func (c *Client) DeleteAutomationMail(ctx context.Context, uuid string) error {
	return c.action(ctx, http.MethodDelete, nil, "automation-mails", uuid)
}
func (c *Client) TriggerAutomation(ctx context.Context, uuid string, subscriberUUIDs []string) error {
	return c.action(ctx, http.MethodPost, Attributes{"subscribers": subscriberUUIDs}, "automations", uuid, "trigger")
}

func (c *Client) TransactionalMails(ctx context.Context, options ListOptions) (*Page[TransactionalMail], error) {
	return list[TransactionalMail](ctx, c, options, "transactional-mails")
}
func (c *Client) TransactionalMail(ctx context.Context, uuid string) (TransactionalMail, error) {
	return resource[TransactionalMail](ctx, c, http.MethodGet, nil, "transactional-mails", uuid)
}
func (c *Client) TransactionalMailTemplates(ctx context.Context, options ListOptions) (*Page[TransactionalMailTemplate], error) {
	return list[TransactionalMailTemplate](ctx, c, options, "transactional-mails", "templates")
}
func (c *Client) TransactionalMailTemplate(ctx context.Context, uuid string) (TransactionalMailTemplate, error) {
	return resource[TransactionalMailTemplate](ctx, c, http.MethodGet, nil, "transactional-mails", "templates", uuid)
}

// SendTransactionMail sends a named template with arbitrary Mailcoach attributes.
// Attachment content must already be base64 encoded. False options are retained.
func (c *Client) SendTransactionMail(ctx context.Context, attributes any) error {
	return c.action(ctx, http.MethodPost, attributes, "transactional-mails", "send")
}
