//go:build integration

package messaging

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"

	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
)

func TestConfirmedPublishCarriesTheWireProperties(t *testing.T) {
	f := newFixture(t)
	c := f.client(brokerURL(t))
	id := uuid.Must(uuid.NewV7())
	if err := c.AsyncRequest(t.Context(), f.key, body("u1"), id); err != nil {
		t.Fatal(err)
	}
	got := f.take("")
	var decoded authv1.ContactCreatedRequest
	if err := proto.Unmarshal(got.Body, &decoded); err != nil || decoded.GetUserId() != "u1" {
		t.Errorf("body %v, %v", decoded.GetUserId(), err)
	}
	if got.ContentType != "application/protobuf" || got.DeliveryMode != 2 || got.Type != f.key || got.MessageId != id.String() {
		t.Errorf("properties %q %d %q %q", got.ContentType, got.DeliveryMode, got.Type, got.MessageId)
	}
}

func TestPublishCreatesAVersion7MessageID(t *testing.T) {
	f := newFixture(t)
	if err := f.client(brokerURL(t)).AsyncRequest(t.Context(), f.key, body("u1"), uuid.Nil); err != nil {
		t.Fatal(err)
	}
	if id, err := uuid.Parse(f.take("").MessageId); err != nil || id.Version() != 7 {
		t.Errorf("message id %v, %v", id, err)
	}
}

func TestPublishToAMissingQueueIsAnError(t *testing.T) {
	f := newFixture(t)
	c := f.client(brokerURL(t))
	if err := c.AsyncRequest(t.Context(), f.key, body("u1"), uuid.Nil); err != nil {
		t.Fatal(err)
	}
	if _, err := f.broker.QueueDelete(f.service+".commands", false, false, false); err != nil {
		t.Fatal(err)
	}
	if err := c.AsyncRequest(t.Context(), f.key, body("u2"), uuid.Nil); err == nil || errors.Is(err, ErrUnconfirmed) {
		t.Fatalf("got %v, want a certain failure", err)
	}
	// The next attempt declares the queues again.
	if err := c.AsyncRequest(t.Context(), f.key, body("u3"), uuid.Nil); err != nil {
		t.Fatal(err)
	}
	if n := f.count(""); n != 1 {
		t.Errorf("messages = %d, want 1", n)
	}
}

func TestPublishRefusesUnknownCommandsAndWrongBodies(t *testing.T) {
	f := newFixture(t)
	c := f.client(brokerURL(t))
	if err := c.AsyncRequest(context.Background(), "nobody:nothing", body("u"), uuid.Nil); err == nil {
		t.Error("unknown command accepted")
	}
	if err := c.AsyncRequest(context.Background(), f.key, &authv1.SigninRequest{}, uuid.Nil); err == nil {
		t.Error("wrong body accepted")
	}
}
