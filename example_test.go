package mailcoach_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/spatie/laravel-mailcoach-sdk-go"
)

func ExampleClient_CreateSubscriber() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":{"uuid":"subscriber-uuid","email":"reader@example.com","subscribed_at":null,"unsubscribed_at":null}}`)
	}))
	defer server.Close()
	client, err := mailcoach.New("api-token", server.URL)
	if err != nil {
		panic(err)
	}
	subscriber, err := client.CreateSubscriber(context.Background(), "list-uuid", mailcoach.Attributes{"email": "reader@example.com"})
	if err != nil {
		panic(err)
	}
	fmt.Println(subscriber.Email, subscriber.IsUnconfirmed())
	// Output: reader@example.com true
}
