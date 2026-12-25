//go:build integration

package main

import (
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"google.golang.org/protobuf/proto"

	notificationv1 "distributed-systems/platform/libs/go/gen/notification/v1"
)

// takeCreateContact waits for the command about a user and removes it.
func takeCreateContact(t *testing.T, url, userID string) {
	t.Helper()
	takeCommand(t, url, "notification:create-contact", func(body []byte) bool {
		var command notificationv1.CreateContactRequest
		return proto.Unmarshal(body, &command) == nil && command.GetUserId() == userID
	})
}

// takeCommand waits for the command of this kind that matches, removes it and returns its
// headers. Every other message goes back to the queue.
func takeCommand(t *testing.T, url, kind string, matches func([]byte) bool) amqp.Table {
	t.Helper()
	conn, err := amqp.Dial(url)
	if err != nil {
		t.Fatal("cannot reach RabbitMQ:", err)
	}
	// Closing returns the unacknowledged messages.
	defer func() { _ = conn.Close() }()
	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); {
		delivery, ok, err := ch.Get("notification.commands", false)
		if err != nil {
			// The queue appears with the first publish, and a failed get closes the channel.
			if ch, err = conn.Channel(); err != nil {
				t.Fatal(err)
			}
		}
		if !ok {
			time.Sleep(20 * time.Millisecond)
			continue
		}
		if delivery.Type == kind && matches(delivery.Body) {
			if err := delivery.Ack(false); err != nil {
				t.Fatal(err)
			}
			return delivery.Headers
		}
	}
	t.Fatalf("the %s command was not sent", kind)
	return nil
}
