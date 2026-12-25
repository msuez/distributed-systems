package events

import (
	"context"
	"errors"
	"fmt"

	"github.com/twmb/franz-go/pkg/kerr"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/pkg/kmsg"
)

// The shape of a topic, as asyncapi/events.yaml sets it.
const (
	partitions = 3
	replicas   = 1
)

func (c *Client) open() (*kgo.Client, error) {
	if c.closed {
		return nil, errors.New("the client is closed")
	}
	if c.producer == nil {
		producer, err := kgo.NewClient(c.options...)
		if err != nil {
			return nil, err
		}
		c.producer, c.created = producer, map[string]bool{}
	}
	return c.producer, nil
}

func (c *Client) reset() {
	if c.producer != nil {
		c.producer.Close()
	}
	c.producer, c.created = nil, nil
}

// createTopics creates the topics of records that this connection has not seen yet: the broker
// does not create them on its own. One that exists already is fine.
func (c *Client) createTopics(ctx context.Context, records []*kgo.Record) error {
	request := kmsg.NewPtrCreateTopicsRequest()
	asked := map[string]bool{}
	for _, record := range records {
		if c.created[record.Topic] || asked[record.Topic] {
			continue
		}
		asked[record.Topic] = true
		topic := kmsg.NewCreateTopicsRequestTopic()
		topic.Topic, topic.NumPartitions, topic.ReplicationFactor = record.Topic, partitions, replicas
		request.Topics = append(request.Topics, topic)
	}
	if len(request.Topics) == 0 {
		return nil
	}
	response, err := request.RequestWith(ctx, c.producer)
	if err != nil {
		return fmt.Errorf("create topics: %w", err)
	}
	for _, topic := range response.Topics {
		err := kerr.ErrorForCode(topic.ErrorCode)
		if err != nil && !errors.Is(err, kerr.TopicAlreadyExists) {
			return fmt.Errorf("create topic %s: %w", topic.Topic, err)
		}
		c.created[topic.Topic] = true
	}
	return nil
}
