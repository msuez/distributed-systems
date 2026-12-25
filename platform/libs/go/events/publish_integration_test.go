//go:build integration

package events

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/twmb/franz-go/pkg/kmsg"

	identityv1 "distributed-systems/platform/libs/go/gen/identity/v1"
)

func TestPublishCreatesTheTopicAndWritesTheContract(t *testing.T) {
	topic := newTopic(t)
	c := client(t, topic)
	traced, plain := event(topic, "u1"), event(topic, "u1")
	traced.Traceparent = "00-07000000000000000000000000000000-0700000000000000-01"
	publish(t, c, traced, plain)
	records := read(t, topic, count(2))
	first := records[0]
	if string(first.Key) != "u1" || userID(t, first) != "u1" || len(first.Headers) != 2 {
		t.Errorf("key %q, headers %v", first.Key, first.Headers)
	}
	if header(first, "message-id") != traced.ID.String() || header(first, "traceparent") != traced.Traceparent {
		t.Errorf("headers %v", first.Headers)
	}
	if len(records[1].Headers) != 1 || header(records[1], "message-id") != plain.ID.String() {
		t.Errorf("headers without a trace %v", records[1].Headers)
	}
	request := kmsg.NewPtrMetadataRequest()
	asked := kmsg.NewMetadataRequestTopic()
	asked.Topic = &topic
	request.Topics = append(request.Topics, asked)
	answer, err := request.RequestWith(t.Context(), raw(t))
	if err != nil || len(answer.Topics) != 1 || len(answer.Topics[0].Partitions) != 3 ||
		len(answer.Topics[0].Partitions[0].Replicas) != 1 {
		t.Errorf("topic is not 3 partitions with 1 replica: %v", err)
	}
}

func TestTwoClientsCreateOneTopicAtOnce(t *testing.T) {
	topic := newTopic(t)
	clients := []*Client{client(t, topic), client(t, topic)}
	var wg sync.WaitGroup
	for i, c := range clients {
		wg.Go(func() {
			if n, err := c.Publish(t.Context(), event(topic, fmt.Sprint(i))); err != nil || n != 1 {
				t.Errorf("client %d published %d, %v", i, n, err)
			}
		})
	}
	wg.Wait()
	read(t, topic, count(2))
}

func TestOrderIsKeptPerKey(t *testing.T) {
	topic := newTopic(t)
	c := client(t, topic)
	want := map[string][]string{}
	for range 2 {
		var batch []Event
		for i := range 60 {
			e := event(topic, fmt.Sprintf("user-%d", i%6))
			want[e.Key] = append(want[e.Key], e.ID.String())
			batch = append(batch, e)
		}
		publish(t, c, batch...)
	}
	got := map[string][]string{}
	for _, record := range read(t, topic, count(120)) {
		got[string(record.Key)] = append(got[string(record.Key)], header(record, "message-id"))
	}
	for key, ids := range want {
		if !slices.Equal(got[key], ids) {
			t.Errorf("%s: got %v, want %v", key, got[key], ids)
		}
	}
}

func TestPartlyAcknowledgedBatchCountsOnlyItsBeginning(t *testing.T) {
	topic := newTopic(t)
	c := client(t, topic)
	first, huge, last := event(topic, "u1"), event(topic, "u1"), event(topic, "u1")
	huge.Body = &identityv1.UserRegistered{UserId: strings.Repeat("x", 2<<20)}
	n, err := c.Publish(t.Context(), first, huge, last)
	if err == nil || n != 1 {
		t.Fatalf("acknowledged %d, %v", n, err)
	}
	if got := header(read(t, topic, count(1))[0], "message-id"); got != first.ID.String() {
		t.Errorf("the topic starts with %s", got)
	}
	publish(t, c, event(topic, "u1"))
}
