package mailcoach

import (
	"context"
	"errors"
	"maps"
	"strings"
)

var (
	ErrMissingEmail     = errors.New("mailcoach: model email is required")
	ErrMissingEmailList = errors.New("mailcoach: model email list UUID is required")
)

// SubscriberModel supplies the PHP trait's customizable model methods.
// Implement it on your own model. No database columns or framework are required.
type SubscriberModel interface {
	MailcoachEmail() string
	MailcoachEmailListUUID() string
	MailcoachAttributes() Attributes
}

// Subscription performs synchronous, uncached operations for a model.
// The model is read on each call, so changes to its email or list take effect.
type Subscription struct {
	client *Client
	model  SubscriberModel
}

func (c *Client) ForModel(model SubscriberModel) *Subscription {
	return &Subscription{client: c, model: model}
}

// Subscriber looks up the model in its default list or one optional override.
// An override applies only to this call. A blank override is an error.
func (s *Subscription) Subscriber(ctx context.Context, listUUID ...string) (*Subscriber, error) {
	list, email, err := s.resolve(listUUID)
	if err != nil {
		return nil, err
	}
	return s.client.FindByEmail(ctx, list, email)
}

func (s *Subscription) IsSubscribed(ctx context.Context, listUUID ...string) (bool, error) {
	subscriber, err := s.Subscriber(ctx, listUUID...)
	return subscriber != nil && subscriber.IsSubscribed(), err
}

// Subscribe creates a missing subscriber but leaves existing records unchanged.
// Explicit attributes override model attributes, except the model always owns email.
func (s *Subscription) Subscribe(ctx context.Context, attributes Attributes, listUUID ...string) error {
	_, err := s.findOrCreate(ctx, attributes, listUUID)
	return err
}

// Unsubscribe does nothing if the model has no subscriber.
func (s *Subscription) Unsubscribe(ctx context.Context, listUUID ...string) error {
	subscriber, err := s.Subscriber(ctx, listUUID...)
	if err != nil || subscriber == nil {
		return err
	}
	return s.client.UnsubscribeSubscriber(ctx, subscriber.UUID)
}

// Resubscribe creates a missing subscriber using server confirmation defaults.
// Active and unconfirmed existing subscribers remain unchanged.
func (s *Subscription) Resubscribe(ctx context.Context, listUUID ...string) error {
	subscriber, err := s.findOrCreate(ctx, nil, listUUID)
	if err != nil {
		return err
	}
	if subscriber.UnsubscribedAt == nil {
		return nil
	}
	return s.client.ResubscribeSubscriber(ctx, subscriber.UUID)
}

// Tag creates a missing subscriber, then adds tags without replacing existing tags.
// Empty tags do nothing, including making no lookup request.
func (s *Subscription) Tag(ctx context.Context, tags []string, listUUID ...string) error {
	if len(tags) == 0 {
		return nil
	}
	subscriber, err := s.findOrCreate(ctx, nil, listUUID)
	if err != nil {
		return err
	}
	return s.client.AddSubscriberTags(ctx, subscriber.UUID, tags)
}

// Untag removes only the supplied tags and never creates a subscriber.
func (s *Subscription) Untag(ctx context.Context, tags []string, listUUID ...string) error {
	if len(tags) == 0 {
		return nil
	}
	subscriber, err := s.Subscriber(ctx, listUUID...)
	if err != nil || subscriber == nil {
		return err
	}
	return s.client.RemoveSubscriberTags(ctx, subscriber.UUID, tags)
}

func (s *Subscription) findOrCreate(ctx context.Context, attributes Attributes, override []string) (*Subscriber, error) {
	list, email, err := s.resolve(override)
	if err != nil {
		return nil, err
	}
	subscriber, err := s.client.FindByEmail(ctx, list, email)
	if err != nil || subscriber != nil {
		return subscriber, err
	}
	merged := Attributes{}
	maps.Copy(merged, s.model.MailcoachAttributes())
	maps.Copy(merged, attributes)
	merged["email"] = email
	created, err := s.client.CreateSubscriber(ctx, list, merged)
	if err != nil {
		return nil, err
	}
	return &created, nil
}

func (s *Subscription) resolve(override []string) (string, string, error) {
	if len(override) > 1 {
		return "", "", errors.New("mailcoach: at most one list override is allowed")
	}
	var list string
	if len(override) == 1 {
		list = override[0]
	} else {
		list = s.model.MailcoachEmailListUUID()
	}
	if strings.TrimSpace(list) == "" {
		return "", "", ErrMissingEmailList
	}
	email := s.model.MailcoachEmail()
	if strings.TrimSpace(email) == "" {
		return "", "", ErrMissingEmail
	}
	return list, email, nil
}
