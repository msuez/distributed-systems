package messaging

import (
	"context"
	"errors"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func TestPublishBoundsTheWaitForItsTurn(t *testing.T) {
	p := newPublisher("amqp://127.0.0.1:1")
	p.turn <- struct{}{} // another publish is stuck
	done := make(chan error, 1)
	go func() { done <- p.publish(context.Background(), "auth", "auth.commands", amqp.Publishing{}) }()
	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("got %v, want a deadline error", err)
		}
	case <-time.After(confirmTimeout + 2*time.Second):
		t.Error("still waiting for its turn")
	}
}
