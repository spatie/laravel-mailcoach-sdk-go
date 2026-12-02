package mailcoach

// Attributes accepts all Mailcoach attributes, including installation-specific
// fields. Create and update methods also accept application-defined structs.
type Attributes map[string]any

// Subscriber is a remote subscriber, not a database model. Timestamps retain
// the server's format. Unknown fields are preserved when using encoding/json/v2.
type Subscriber struct {
	UUID            string         `json:"uuid"`
	EmailListUUID   string         `json:"email_list_uuid"`
	Email           string         `json:"email"`
	FirstName       *string        `json:"first_name"`
	LastName        *string        `json:"last_name"`
	ExtraAttributes any            `json:"extra_attributes"`
	Tags            []string       `json:"tags"`
	SubscribedAt    *string        `json:"subscribed_at"`
	UnsubscribedAt  *string        `json:"unsubscribed_at"`
	CreatedAt       *string        `json:"created_at"`
	UpdatedAt       *string        `json:"updated_at"`
	Extra           map[string]any `json:",embed"`
}

func (s Subscriber) IsSubscribed() bool  { return s.SubscribedAt != nil && s.UnsubscribedAt == nil }
func (s Subscriber) IsUnconfirmed() bool { return s.SubscribedAt == nil && s.UnsubscribedAt == nil }

// EmailList contains list settings. Additional settings remain in Extra.
type EmailList struct {
	UUID                             string         `json:"uuid"`
	Name                             string         `json:"name"`
	ActiveSubscribersCount           int            `json:"active_subscribers_count"`
	CampaignsFeedEnabled             bool           `json:"campaigns_feed_enabled"`
	DefaultFromEmail                 string         `json:"default_from_email"`
	DefaultFromName                  *string        `json:"default_from_name"`
	DefaultReplyToMail               *string        `json:"default_reply_to_mail"`
	AllowFormSubscriptions           bool           `json:"allow_form_subscriptions"`
	HoneypotField                    *string        `json:"honeypot_field"`
	RedirectAfterSubscribed          *string        `json:"redirect_after_subscribed"`
	RedirectAfterAlreadySubscribed   *string        `json:"redirect_after_already_subscribed"`
	RedirectAfterSubscriptionPending *string        `json:"redirect_after_subscription_pending"`
	RedirectAfterUnsubscribed        *string        `json:"redirect_after_unsubscribed"`
	RequiresConfirmation             bool           `json:"requires_confirmation"`
	ConfirmationMailSubject          *string        `json:"confirmation_mail_subject"`
	ConfirmationMailContent          *string        `json:"confirmation_mail_content"`
	ConfirmationMailableClass        *string        `json:"confirmation_mailable_class"`
	CampaignMailer                   *string        `json:"campaign_mailer"`
	AutomationMailer                 *string        `json:"automation_mailer"`
	TransactionalMailer              *string        `json:"transactional_mailer"`
	ReportRecipients                 *string        `json:"report_recipients"`
	ReportCampaignSent               bool           `json:"report_campaign_sent"`
	ReportCampaignSummary            bool           `json:"report_campaign_summary"`
	ReportEmailListSummary           bool           `json:"report_email_list_summary"`
	EmailListSummarySentAt           *string        `json:"email_list_summary_sent_at"`
	CreatedAt                        *string        `json:"created_at"`
	UpdatedAt                        *string        `json:"updated_at"`
	Extra                            map[string]any `json:",embed"`
}

// Campaign contains content, delivery state and statistics.
type Campaign struct {
	UUID                      string         `json:"uuid"`
	Name                      string         `json:"name"`
	Subject                   *string        `json:"subject"`
	EmailListUUID             *string        `json:"email_list_uuid"`
	FromEmail                 *string        `json:"from_email"`
	FromName                  *string        `json:"from_name"`
	Status                    string         `json:"status"`
	HTML                      *string        `json:"html"`
	MailableClass             *string        `json:"mailable_class"`
	UTMTags                   bool           `json:"utm_tags"`
	SentToNumberOfSubscribers int            `json:"sent_to_number_of_subscribers"`
	SegmentClass              *string        `json:"segment_class"`
	SegmentDescription        string         `json:"segment_description"`
	OpenCount                 int            `json:"open_count"`
	UniqueOpenCount           int            `json:"unique_open_count"`
	OpenRate                  float64        `json:"open_rate"`
	ClickCount                int            `json:"click_count"`
	UniqueClickCount          int            `json:"unique_click_count"`
	ClickRate                 float64        `json:"click_rate"`
	UnsubscribeCount          int            `json:"unsubscribe_count"`
	UnsubscribeRate           float64        `json:"unsubscribe_rate"`
	BounceCount               int            `json:"bounce_count"`
	BounceRate                float64        `json:"bounce_rate"`
	SentAt                    *string        `json:"sent_at"`
	StatisticsCalculatedAt    *string        `json:"statistics_calculated_at"`
	ScheduledAt               *string        `json:"scheduled_at"`
	LastModifiedAt            *string        `json:"last_modified_at"`
	SummaryMailSentAt         *string        `json:"summary_mail_sent_at"`
	CreatedAt                 *string        `json:"created_at"`
	UpdatedAt                 *string        `json:"updated_at"`
	StructuredHTML            *string        `json:"structured_html"`
	EmailHTML                 *string        `json:"email_html"`
	WebviewHTML               *string        `json:"webview_html"`
	TemplateUUID              *string        `json:"template_uuid"`
	Fields                    any            `json:"fields"`
	Extra                     map[string]any `json:",embed"`
}

type Tag struct {
	UUID          string         `json:"uuid"`
	Name          string         `json:"name"`
	EmailListUUID string         `json:"email_list_uuid"`
	CreatedAt     *string        `json:"created_at"`
	UpdatedAt     *string        `json:"updated_at"`
	Extra         map[string]any `json:",embed"`
}

type Template struct {
	UUID           string         `json:"uuid"`
	Name           string         `json:"name"`
	HTML           *string        `json:"html"`
	StructuredHTML *string        `json:"structured_html"`
	CreatedAt      *string        `json:"created_at"`
	UpdatedAt      *string        `json:"updated_at"`
	Extra          map[string]any `json:",embed"`
}

type AutomationMail struct {
	UUID                      string         `json:"uuid"`
	Name                      *string        `json:"name"`
	TemplateUUID              *string        `json:"template_uuid"`
	FromEmail                 *string        `json:"from_email"`
	Subject                   *string        `json:"subject"`
	HTML                      *string        `json:"html"`
	StructuredHTML            *string        `json:"structured_html"`
	EmailHTML                 *string        `json:"email_html"`
	WebviewHTML               *string        `json:"webview_html"`
	Fields                    any            `json:"fields"`
	MailableClass             *string        `json:"mailable_class"`
	UTMTags                   bool           `json:"utm_tags"`
	AddSubscriberTags         bool           `json:"add_subscriber_tags"`
	AddSubscriberLinkTags     bool           `json:"add_subscriber_link_tags"`
	SentToNumberOfSubscribers int            `json:"sent_to_number_of_subscribers"`
	OpenCount                 int            `json:"open_count"`
	UniqueOpenCount           int            `json:"unique_open_count"`
	OpenRate                  float64        `json:"open_rate"`
	ClickCount                int            `json:"click_count"`
	UniqueClickCount          int            `json:"unique_click_count"`
	ClickRate                 float64        `json:"click_rate"`
	CreatedAt                 *string        `json:"created_at"`
	UpdatedAt                 *string        `json:"updated_at"`
	Extra                     map[string]any `json:",embed"`
}

// TransactionalMail recipient fields can be strings or arrays.
type TransactionalMail struct {
	UUID      string         `json:"uuid"`
	Subject   string         `json:"subject"`
	From      string         `json:"from"`
	To        any            `json:"to"`
	CC        any            `json:"cc"`
	BCC       any            `json:"bcc"`
	Body      string         `json:"body"`
	HTML      string         `json:"html"`
	CreatedAt string         `json:"created_at"`
	Extra     map[string]any `json:",embed"`
}

type TransactionalMailTemplate struct {
	UUID      string         `json:"uuid"`
	Name      string         `json:"name"`
	To        any            `json:"to"`
	CC        any            `json:"cc"`
	BCC       any            `json:"bcc"`
	Subject   string         `json:"subject"`
	HTML      string         `json:"html"`
	StoreMail bool           `json:"store_mail"`
	CreatedAt string         `json:"created_at"`
	Extra     map[string]any `json:",embed"`
}

type CampaignOpen struct {
	UUID                    *string        `json:"uuid"`
	SubscriberEmailListUUID string         `json:"subscriber_email_list_uuid"`
	SubscriberUUID          string         `json:"subscriber_uuid"`
	SubscriberEmail         string         `json:"subscriber_email"`
	OpenCount               int            `json:"open_count"`
	FirstOpenedAt           string         `json:"first_opened_at"`
	Extra                   map[string]any `json:",embed"`
}

type CampaignClick struct {
	UUID             string         `json:"uuid"`
	URL              string         `json:"url"`
	UniqueClickCount int            `json:"unique_click_count"`
	ClickCount       int            `json:"click_count"`
	Extra            map[string]any `json:",embed"`
}

type CampaignBounce struct {
	SubscriberUUID          string         `json:"subscriber_uuid"`
	SubscriberEmailListUUID string         `json:"subscriber_email_list_uuid"`
	SubscriberEmail         string         `json:"subscriber_email"`
	BounceCount             int            `json:"bounce_count"`
	Type                    string         `json:"type"`
	CreatedAt               string         `json:"created_at"`
	Extra                   map[string]any `json:",embed"`
}

type CampaignUnsubscribe struct {
	CampaignUUID    string         `json:"campaign_uuid"`
	SubscriberUUID  string         `json:"subscriber_uuid"`
	SubscriberEmail string         `json:"subscriber_email"`
	Extra           map[string]any `json:",embed"`
}
