package mailcoach_test

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"reflect"
	"testing"

	"github.com/spatie/laravel-mailcoach-sdk-go"
)

func resultError[T any](_ T, err error) error { return err }

func TestEndpointContracts(t *testing.T) {
	ctx := context.Background()
	attrs := mailcoach.Attributes{"name": "Custom name", "enabled": false}
	options := mailcoach.ListOptions{}
	for _, test := range []struct {
		method, path string
		body         any
		page         bool
		call         func(*mailcoach.Client) error
	}{
		{"GET", "email-lists", nil, true, func(c *mailcoach.Client) error { return resultError(c.EmailLists(ctx, options)) }},
		{"GET", "email-lists/list", nil, false, func(c *mailcoach.Client) error { return resultError(c.EmailList(ctx, "list")) }},
		{"POST", "email-lists", attrs, false, func(c *mailcoach.Client) error { return resultError(c.CreateEmailList(ctx, attrs)) }},
		{"PUT", "email-lists/list", attrs, false, func(c *mailcoach.Client) error { return resultError(c.UpdateEmailList(ctx, "list", attrs)) }},
		{"DELETE", "email-lists/list", nil, false, func(c *mailcoach.Client) error { return c.DeleteEmailList(ctx, "list") }},
		{"POST", "email-lists/list/tags", attrs, false, func(c *mailcoach.Client) error { return resultError(c.AddTagToEmailList(ctx, "list", attrs)) }},
		{"PUT", "email-lists/list/tags/tag", attrs, false, func(c *mailcoach.Client) error { return resultError(c.UpdateTagOnEmailList(ctx, "list", "tag", attrs)) }},
		{"DELETE", "email-lists/list/tags/tag", nil, false, func(c *mailcoach.Client) error { return c.DeleteTagFromEmailList(ctx, "list", "tag") }},
		{"POST", "email-lists/list/unsubscribe", mailcoach.Attributes{"email": "reader@example.com"}, false, func(c *mailcoach.Client) error { return c.UnsubscribeEmail(ctx, "list", "reader@example.com") }},
		{"GET", "email-lists/list/subscribers", nil, true, func(c *mailcoach.Client) error { return resultError(c.Subscribers(ctx, "list", options)) }},
		{"GET", "subscribers/sub", nil, false, func(c *mailcoach.Client) error { return resultError(c.Subscriber(ctx, "sub")) }},
		{"POST", "email-lists/list/subscribers", attrs, false, func(c *mailcoach.Client) error { return resultError(c.CreateSubscriber(ctx, "list", attrs)) }},
		{"PATCH", "subscribers/sub", attrs, false, func(c *mailcoach.Client) error { return resultError(c.UpdateSubscriber(ctx, "sub", attrs)) }},
		{"DELETE", "subscribers/sub", nil, false, func(c *mailcoach.Client) error { return c.DeleteSubscriber(ctx, "sub") }},
		{"POST", "subscribers/sub/confirm", nil, false, func(c *mailcoach.Client) error { return c.ConfirmSubscriber(ctx, "sub") }},
		{"POST", "subscribers/sub/resend-confirmation", nil, false, func(c *mailcoach.Client) error { return c.ResendConfirmation(ctx, "sub") }},
		{"POST", "subscribers/sub/unsubscribe", nil, false, func(c *mailcoach.Client) error { return c.UnsubscribeSubscriber(ctx, "sub") }},
		{"POST", "subscribers/sub/resubscribe", nil, false, func(c *mailcoach.Client) error { return c.ResubscribeSubscriber(ctx, "sub") }},
		{"POST", "subscribers/sub/tags", mailcoach.Attributes{"tags": []any{"new"}}, false, func(c *mailcoach.Client) error { return c.AddSubscriberTags(ctx, "sub", []string{"new"}) }},
		{"GET", "campaigns/campaign", nil, false, func(c *mailcoach.Client) error { return resultError(c.Campaign(ctx, "campaign")) }},
		{"POST", "campaigns", attrs, false, func(c *mailcoach.Client) error { return resultError(c.CreateCampaign(ctx, attrs)) }},
		{"PUT", "campaigns/campaign", attrs, false, func(c *mailcoach.Client) error { return resultError(c.UpdateCampaign(ctx, "campaign", attrs)) }},
		{"DELETE", "campaigns/campaign", nil, false, func(c *mailcoach.Client) error { return c.DeleteCampaign(ctx, "campaign") }},
		{"GET", "campaigns/campaign/opens", nil, true, func(c *mailcoach.Client) error { return resultError(c.CampaignOpens(ctx, "campaign", options)) }},
		{"GET", "campaigns/campaign/clicks", nil, true, func(c *mailcoach.Client) error { return resultError(c.CampaignClicks(ctx, "campaign", options)) }},
		{"GET", "campaigns/campaign/bounces", nil, true, func(c *mailcoach.Client) error { return resultError(c.CampaignBounces(ctx, "campaign", options)) }},
		{"GET", "campaigns/campaign/unsubscribes", nil, true, func(c *mailcoach.Client) error { return resultError(c.CampaignUnsubscribes(ctx, "campaign", options)) }},
		{"GET", "templates", nil, true, func(c *mailcoach.Client) error { return resultError(c.Templates(ctx, options)) }},
		{"GET", "templates/template", nil, false, func(c *mailcoach.Client) error { return resultError(c.Template(ctx, "template")) }},
		{"POST", "templates", attrs, false, func(c *mailcoach.Client) error { return resultError(c.CreateTemplate(ctx, attrs)) }},
		{"PUT", "templates/template", attrs, false, func(c *mailcoach.Client) error { return resultError(c.UpdateTemplate(ctx, "template", attrs)) }},
		{"DELETE", "templates/template", nil, false, func(c *mailcoach.Client) error { return c.DeleteTemplate(ctx, "template") }},
		{"GET", "automation-mails", nil, true, func(c *mailcoach.Client) error { return resultError(c.AutomationMails(ctx, options)) }},
		{"GET", "automation-mails/mail", nil, false, func(c *mailcoach.Client) error { return resultError(c.AutomationMail(ctx, "mail")) }},
		{"POST", "automation-mails", attrs, false, func(c *mailcoach.Client) error { return resultError(c.CreateAutomationMail(ctx, attrs)) }},
		{"PUT", "automation-mails/mail", attrs, false, func(c *mailcoach.Client) error { return resultError(c.UpdateAutomationMail(ctx, "mail", attrs)) }},
		{"DELETE", "automation-mails/mail", nil, false, func(c *mailcoach.Client) error { return c.DeleteAutomationMail(ctx, "mail") }},
		{"POST", "automations/automation/trigger", mailcoach.Attributes{"subscribers": []any{"one", "two"}}, false, func(c *mailcoach.Client) error { return c.TriggerAutomation(ctx, "automation", []string{"one", "two"}) }},
		{"GET", "transactional-mails", nil, true, func(c *mailcoach.Client) error { return resultError(c.TransactionalMails(ctx, options)) }},
		{"GET", "transactional-mails/mail", nil, false, func(c *mailcoach.Client) error { return resultError(c.TransactionalMail(ctx, "mail")) }},
		{"GET", "transactional-mails/templates", nil, true, func(c *mailcoach.Client) error { return resultError(c.TransactionalMailTemplates(ctx, options)) }},
		{"GET", "transactional-mails/templates/template", nil, false, func(c *mailcoach.Client) error { return resultError(c.TransactionalMailTemplate(ctx, "template")) }},
	} {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != test.method || r.URL.Path != "/nested/api/"+test.path {
					t.Errorf("got %s %s", r.Method, r.URL.Path)
				}
				if test.body != nil {
					var body mailcoach.Attributes
					if err := json.UnmarshalRead(r.Body, &body); err != nil {
						t.Error(err)
					}
					if !reflect.DeepEqual(body, test.body) {
						t.Errorf("body %v, want %v", body, test.body)
					}
				}
				if test.page {
					fmt.Fprint(w, `{"data":[{"uuid":"resource"}],"links":{},"meta":{}}`)
				} else {
					fmt.Fprint(w, `{"data":{"uuid":"resource"}}`)
				}
			})
			if err := test.call(client); err != nil {
				t.Fatal(err)
			}
		})
	}
}
