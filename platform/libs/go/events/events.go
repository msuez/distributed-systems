// Package events publishes domain events to Kafka. An event is a fact that any number of services
// may read: it is delivered at least once, and the events of one key stay in order.
package events

import (
	"errors"
	"net"
	"strings"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// publishTimeout bounds one publish, from waiting for its turn to the last acknowledgement.
const publishTimeout = 3 * time.Second

// Client publishes the events of one service. It connects when it first needs to, and again after
// a failure.
type Client struct {
	// Tests replace the dialer and accept topics of their own.
	options []kgo.Opt
	lookup  func(topic string) (protoreflect.MessageType, error)

	turn chan struct{}
	// The rest is guarded by turn.
	producer *kgo.Client
	created  map[string]bool
	closed   bool
}

// Connect returns a client for brokers, a comma-separated list of host:port. It does not dial, so
// an unreachable broker does not stop the caller from starting.
func Connect(brokers string) (*Client, error) {
	seeds := strings.Split(brokers, ",")
	for _, seed := range seeds {
		if host, port, err := net.SplitHostPort(seed); err != nil || host == "" || port == "" {
			return nil, errors.New("events: brokers must be a list of host:port")
		}
	}
	return &Client{
		options: []kgo.Opt{
			kgo.SeedBrokers(seeds...),
			// Every publish is acknowledged by all in-sync replicas, the library's default.
			kgo.ProducerLinger(0),
			// Events are a few bytes, and apache/kafka-native cannot read snappy, the library's default.
			kgo.ProducerBatchCompression(kgo.NoCompression()),
			// A new topic has to be seen well within publishTimeout.
			kgo.MetadataMinAge(100 * time.Millisecond),
			kgo.DisableClientMetrics(),
		},
		lookup: messageType,
		turn:   make(chan struct{}, 1),
	}, nil
}

// Close waits for the publish in progress, which is bounded, and closes the connections.
func (c *Client) Close() {
	c.turn <- struct{}{}
	defer func() { <-c.turn }()
	c.reset()
	c.closed = true
}
