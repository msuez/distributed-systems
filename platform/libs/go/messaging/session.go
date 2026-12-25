package messaging

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"
)

const (
	// maxHandlers is both the prefetch and, with it, the number of handlers at once.
	maxHandlers = 10
	// drainTimeout covers a handler that uses all its time and then has to publish a retry.
	drainTimeout = handlerTimeout + confirmTimeout
	consumerTag  = "consumer"
)

// session consumes over one connection until it is lost or ctx ends. consuming reports whether
// it got as far as receiving messages.
func (c *Client) session(ctx context.Context, handlers map[string]Handler) (consuming bool, err error) {
	conn, err := dial(c.url)
	if err != nil {
		return false, err
	}
	// Deferred first, so it runs after the handlers have finished and acknowledged.
	defer closeConnection(conn)
	channel, err := conn.Channel()
	if err != nil {
		return false, err
	}
	if err := declare(channel, c.service); err != nil {
		return false, err
	}
	if err := channel.Qos(maxHandlers, 0, false); err != nil {
		return false, err
	}
	deliveries, err := channel.Consume(commandQueue(c.service), consumerTag, false, false, false, false, nil)
	if err != nil {
		return false, err
	}
	var running sync.WaitGroup
	defer wait(ctx, &running)
	for {
		select {
		case <-ctx.Done():
			// A broker that does not answer must not hold up the shutdown.
			stuck := time.AfterFunc(confirmTimeout, func() { closeConnection(conn) })
			defer stuck.Stop()
			return true, channel.Cancel(consumerTag, false)
		case delivery, open := <-deliveries:
			if !open {
				return true, errors.New("the broker closed the consumer")
			}
			// Once stopping, a message stays unacknowledged and returns to the queue on close.
			if ctx.Err() == nil {
				running.Go(func() { c.process(ctx, handlers, delivery) })
			}
		}
	}
}

func wait(ctx context.Context, running *sync.WaitGroup) {
	done := make(chan struct{})
	go func() {
		running.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(drainTimeout):
		slog.WarnContext(ctx, "handlers did not finish; their messages will be delivered again")
	}
}
