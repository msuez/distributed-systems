package messaging

import (
	"context"
	"log/slog"
	"math/rand/v2"
	"strconv"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// retry moves a copy of the message to the delay queue of this attempt, and only then
// acknowledges the original. The broker's dead-letter headers are left behind.
func (c *Client) retry(ctx context.Context, log *slog.Logger, d amqp.Delivery, attempt int) {
	headers := amqp.Table{attemptHeader: strconv.Itoa(attempt + 1)}
	if parent, ok := d.Headers[traceHeader]; ok {
		headers[traceHeader] = parent
	}
	delay := c.delays[attempt]
	// Up to a fifth either way, so that messages which failed together do not return together.
	delay += rand.N(delay*2/5+1) - delay/5 //nolint:gosec // jitter needs no secrecy
	queue := commandQueue(c.service) + retrySuffixes[attempt]
	err := c.publisher.publish(ctx, c.service, queue, amqp.Publishing{
		Headers: headers, ContentType: d.ContentType, DeliveryMode: amqp.Persistent,
		Type: d.Type, MessageId: d.MessageId, Body: d.Body,
		Expiration: strconv.FormatInt(delay.Milliseconds(), 10),
	})
	if err != nil {
		log.ErrorContext(ctx, "retry not published", "error", err)
		time.Sleep(requeuePause)
		settle(ctx, log, d.Nack(false, true))
		return
	}
	settle(ctx, log, d.Ack(false))
}
