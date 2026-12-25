//go:build integration

package events

import (
	"context"
	"crypto/rand"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/pkg/kmsg"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	identityv1 "distributed-systems/platform/libs/go/gen/identity/v1"
)

const patience = 10 * time.Second

func brokers(t *testing.T) string {
	t.Helper()
	address := os.Getenv("KAFKA_BROKERS")
	if address == "" {
		t.Fatal("KAFKA_BROKERS is not set")
	}
	return address
}

func raw(t *testing.T, options ...kgo.Opt) *kgo.Client {
	t.Helper()
	client, err := kgo.NewClient(append(options, kgo.SeedBrokers(strings.Split(brokers(t), ",")...))...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(client.Close)
	return client
}

// newTopic returns a topic name of this test alone, and deletes the topic afterwards.
func newTopic(t *testing.T) string {
	t.Helper()
	topic := "test.events." + strings.ToLower(rand.Text())
	admin := raw(t)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), patience)
		defer cancel()
		request := kmsg.NewPtrDeleteTopicsRequest()
		request.TopicNames = []string{topic}
		deleted := kmsg.NewDeleteTopicsRequestTopic()
		deleted.Topic = &topic
		request.Topics = append(request.Topics, deleted)
		if _, err := request.RequestWith(ctx, admin); err != nil {
			t.Log("topic not deleted:", err)
		}
	})
	return topic
}

// client is a client that also accepts topic, which carries UserRegistered.
func client(t *testing.T, topic string, options ...kgo.Opt) *Client {
	t.Helper()
	c, err := Connect(brokers(t))
	if err != nil {
		t.Fatal(err)
	}
	c.options = append(c.options, options...)
	c.lookup = func(name string) (protoreflect.MessageType, error) {
		if name != topic {
			return messageType(name)
		}
		return messageType(UserRegistered)
	}
	t.Cleanup(c.Close)
	return c
}

func event(topic, key string) Event {
	return Event{Topic: topic, Key: key, ID: uuid.Must(uuid.NewV7()), Body: &identityv1.UserRegistered{UserId: key}}
}

// read returns records of topic from the start until done says it has seen enough.
func read(t *testing.T, topic string, done func([]*kgo.Record) bool) (records []*kgo.Record) {
	t.Helper()
	consumer := raw(t, kgo.ConsumeTopics(topic), kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()))
	ctx, cancel := context.WithTimeout(t.Context(), patience)
	defer cancel()
	for !done(records) {
		fetches := consumer.PollFetches(ctx)
		if ctx.Err() != nil {
			t.Fatalf("read %d records and no more", len(records))
		}
		records = append(records, fetches.Records()...)
	}
	return records
}

func count(n int) func([]*kgo.Record) bool {
	return func(records []*kgo.Record) bool { return len(records) >= n }
}

func header(record *kgo.Record, name string) string {
	for _, h := range record.Headers {
		if h.Key == name {
			return string(h.Value)
		}
	}
	return ""
}

func userID(t *testing.T, record *kgo.Record) string {
	t.Helper()
	body := &identityv1.UserRegistered{}
	if err := proto.Unmarshal(record.Value, body); err != nil {
		t.Fatal(err)
	}
	return body.GetUserId()
}

func publish(t *testing.T, c *Client, events ...Event) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), patience)
	defer cancel()
	if n, err := c.Publish(ctx, events...); err != nil || n != len(events) {
		t.Fatalf("published %d of %d, %v", n, len(events), err)
	}
}
