package events_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"distributed-systems/platform/libs/go/events"
	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
	identityv1 "distributed-systems/platform/libs/go/gen/identity/v1"
)

func TestConnectRejectsAnAddressWithoutAPort(t *testing.T) {
	for _, brokers := range []string{"", "kafka", "kafka:9092,", "kafka:9092,other"} {
		if _, err := events.Connect(brokers); err == nil {
			t.Errorf("%q was accepted", brokers)
		}
	}
}

func TestAnUnreachableBrokerFailsThePublishAndNotTheStart(t *testing.T) {
	start := time.Now()
	c, err := events.Connect("127.0.0.1:1,127.0.0.1:2")
	if err != nil || time.Since(start) > time.Second {
		t.Fatalf("connect took %v, %v", time.Since(start), err)
	}
	defer c.Close()
	n, err := c.Publish(context.Background(), events.Event{
		Topic: events.UserRegistered, Key: "u1", ID: uuid.Must(uuid.NewV7()), Body: &identityv1.UserRegistered{},
	})
	if took := time.Since(start); n != 0 || err == nil || took > 6*time.Second {
		t.Errorf("published %d after %v, %v", n, took, err)
	}
}

func TestPublishRefusesWhatBreaksTheContract(t *testing.T) {
	c, err := events.Connect("127.0.0.1:1")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	good := events.Event{
		Topic: events.UserRegistered, Key: "u1", ID: uuid.Must(uuid.NewV7()), Body: &identityv1.UserRegistered{},
	}
	for name, change := range map[string]func(*events.Event){
		"unknown topic": func(e *events.Event) { e.Topic = "identity.user.deleted.v1" },
		"other message": func(e *events.Event) { e.Body = &authv1.ContactCreatedRequest{} },
		"no body":       func(e *events.Event) { e.Body = nil },
		"random id":     func(e *events.Event) { e.ID = uuid.New() },
		"no key":        func(e *events.Event) { e.Key = "" },
	} {
		bad := good
		change(&bad)
		start := time.Now()
		if n, err := c.Publish(t.Context(), good, bad); n != 0 || err == nil || time.Since(start) > time.Second {
			t.Errorf("%s: published %d after %v, %v", name, n, time.Since(start), err)
		}
	}
}

func TestRegistryHoldsUserRegistered(t *testing.T) {
	body, err := events.New(events.UserRegistered)
	if _, ok := body.(*identityv1.UserRegistered); err != nil || !ok {
		t.Errorf("got %T, %v", body, err)
	}
	if _, err := events.New("identity.user.deleted.v1"); err == nil {
		t.Error("an unknown topic has a message")
	}
}
