//go:build integration

package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"distributed-systems/platform/libs/go/events"
)

// awaitRegistration reads the shared topic until the event about userID is there.
func awaitRegistration(t *testing.T, brokers, userID string) {
	t.Helper()
	consumer, err := kgo.NewClient(kgo.SeedBrokers(strings.Split(brokers, ",")...),
		kgo.ConsumeTopics(events.UserRegistered),
		// Only what is recent: the topic keeps the events of earlier runs.
		kgo.ConsumeResetOffset(kgo.NewOffset().AfterMilli(time.Now().Add(-time.Minute).UnixMilli())))
	if err != nil {
		t.Fatal(err)
	}
	defer consumer.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	for ctx.Err() == nil {
		for _, record := range consumer.PollFetches(ctx).Records() {
			if string(record.Key) == userID {
				return
			}
		}
	}
	t.Fatal("the registration was not announced")
}
