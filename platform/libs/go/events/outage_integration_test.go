//go:build integration

package events

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

// failsInTime publishes once and expects an error within the bound.
func failsInTime(t *testing.T, c *Client, batch []Event) {
	t.Helper()
	start := time.Now()
	n, err := c.Publish(t.Context(), batch...)
	if took := time.Since(start); err == nil || n != 0 || took > publishTimeout+3*time.Second {
		t.Fatalf("published %d in %v, %v", n, took, err)
	}
}

// eventually publishes the batch again until the broker has all of it, as a relay does.
func eventually(t *testing.T, c *Client, batch []Event) {
	t.Helper()
	for deadline := time.Now().Add(patience); ; time.Sleep(100 * time.Millisecond) {
		n, err := c.Publish(t.Context(), batch...)
		if batch = batch[n:]; len(batch) == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the client did not recover:", err)
		}
	}
}

func TestOutagesLoseNothing(t *testing.T) {
	topic := newTopic(t)
	p := newProxy(t)
	c := client(t, topic, p.dialer()) // with the broker unreachable
	atStart := []Event{event(topic, "u1"), event(topic, "u1")}
	failsInTime(t, c, atStart)
	p.set(true, false)
	eventually(t, c, atStart)

	// The broker takes the events and its answers are lost, then the connection drops.
	p.set(true, true)
	inTheMiddle := []Event{event(topic, "u1"), event(topic, "u1")}
	cut := time.AfterFunc(time.Second, func() { p.set(false, false) })
	defer cut.Stop()
	failsInTime(t, c, inTheMiddle)
	failsInTime(t, c, inTheMiddle)
	p.set(true, false)
	eventually(t, c, inTheMiddle)

	var want []string
	for _, e := range append(atStart, inTheMiddle...) {
		want = append(want, e.ID.String())
	}
	firstSeen := func(records []*kgo.Record) (ids []string) {
		for _, record := range records {
			if id := header(record, "message-id"); !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
		return ids
	}
	records := read(t, topic, func(records []*kgo.Record) bool { return len(firstSeen(records)) >= len(want) })
	if got := firstSeen(records); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestCloseDoesNotWaitForAnAbsentBroker(t *testing.T) {
	topic := newTopic(t)
	p := newProxy(t)
	c := client(t, topic, p.dialer())
	p.set(true, true)
	ctx, cancel := context.WithCancel(t.Context())
	published := make(chan error, 1)
	go func() {
		_, err := c.Publish(ctx, event(topic, "u1"))
		published <- err
	}()
	time.Sleep(200 * time.Millisecond)
	start := time.Now()
	cancel()
	c.Close()
	if err := <-published; err == nil || time.Since(start) > 2*time.Second {
		t.Errorf("err %v, took %v", err, time.Since(start))
	}
	if _, err := c.Publish(t.Context(), event(topic, "u1")); err == nil {
		t.Error("a closed client published")
	}
}
