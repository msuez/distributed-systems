// Package messaging sends and consumes asynchronous commands over RabbitMQ. A command is
// addressed by its "<service>:<action>" key, delivered at least once, and confirmed by the
// broker before AsyncRequest returns.
package messaging

import (
	"errors"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"google.golang.org/protobuf/reflect/protoreflect"

	"distributed-systems/platform/libs/go/rpc"
)

const (
	contentType = "application/protobuf"
	// confirmTimeout bounds one publish, from waiting for its turn to the broker's confirmation.
	confirmTimeout = 3 * time.Second
)

// ErrUnconfirmed means that a message was sent and the broker did not confirm it in time, so it may
// or may not have it. Any other failure means that it does not.
var ErrUnconfirmed = errors.New("no confirmation from the broker")

// Client is the messaging side of one service. It connects when it first needs to, and again
// after a connection is lost.
type Client struct {
	url, service string
	publisher    *publisher
	// Tests shorten the delays and add commands of their own.
	delays [3]time.Duration
	lookup func(key string) (target string, input protoreflect.MessageDescriptor, err error)
}

// Connect returns the client of service, the name that prefixes its queues. It does not dial,
// so an unreachable broker does not stop the caller from starting.
func Connect(url, service string) (*Client, error) {
	// The parse error may quote the URL, which carries a password.
	if _, err := amqp.ParseURI(url); err != nil {
		return nil, errors.New("messaging: AMQP URL is not valid")
	}
	if service == "" {
		return nil, errors.New("messaging: service name is required")
	}
	return &Client{
		url: url, service: service, publisher: newPublisher(url),
		delays: [3]time.Duration{time.Second, 5 * time.Second, 30 * time.Second},
		lookup: command,
	}, nil
}

// Close closes the publishing connection. Consume closes its own.
func (c *Client) Close() { c.publisher.close() }

func command(key string) (string, protoreflect.MessageDescriptor, error) {
	target, method, err := rpc.Command(key)
	if err != nil {
		return "", nil, err
	}
	return target, method.Input(), nil
}
