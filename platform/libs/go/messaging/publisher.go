package messaging

import (
	"context"
	"errors"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

// publisher keeps one confirming channel and publishes one message at a time on it, so that a
// returned message is always the one just sent. It never retries: its caller does.
type publisher struct {
	url  string
	turn chan struct{}
	// The rest is guarded by turn.
	conn     *amqp.Connection
	channel  *amqp.Channel
	returns  chan amqp.Return
	declared map[string]bool
	closed   bool
}

func newPublisher(url string) *publisher {
	return &publisher{url: url, turn: make(chan struct{}, 1)}
}

// publish returns once the broker has the message in the queue of target.
func (p *publisher) publish(ctx context.Context, target, queue string, message amqp.Publishing) error {
	ctx, cancel := context.WithTimeout(ctx, confirmTimeout)
	defer cancel()
	select {
	case p.turn <- struct{}{}:
		defer func() { <-p.turn }()
	case <-ctx.Done():
		return fmt.Errorf("messaging: publish: %w", ctx.Err())
	}
	err := p.send(ctx, target, queue, message)
	if err != nil {
		// Whatever failed, the next publish starts over and declares the queues again.
		p.reset()
		return fmt.Errorf("messaging: publish to %s: %w", queue, err)
	}
	return nil
}

func (p *publisher) send(ctx context.Context, target, queue string, message amqp.Publishing) error {
	if err := p.open(); err != nil {
		return err
	}
	// The library's calls take no context, so closing the connection is what unblocks them.
	conn := p.conn
	stop := context.AfterFunc(ctx, func() { closeConnection(conn) })
	defer stop()
	if !p.declared[target] {
		if err := declare(p.channel, target); err != nil {
			return err
		}
		p.declared[target] = true
	}
	confirmation, err := p.channel.PublishWithDeferredConfirmWithContext(ctx, "", queue, true, false, message)
	if err != nil {
		return err
	}
	acked, err := confirmation.WaitContext(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnconfirmed, err)
	}
	if !acked && p.channel.IsClosed() {
		return ErrUnconfirmed // the library ends the wait this way when the connection is lost
	}
	if !acked {
		return errors.New("the broker refused the message")
	}
	// The broker returns an unroutable message before it confirms it.
	select {
	case returned, ok := <-p.returns:
		if ok {
			return fmt.Errorf("returned: %s", returned.ReplyText)
		}
	default:
	}
	return nil
}

func (p *publisher) open() error {
	if p.closed {
		return errors.New("the client is closed")
	}
	if p.channel != nil && !p.channel.IsClosed() {
		return nil
	}
	p.reset()
	conn, err := dial(p.url)
	if err != nil {
		return err
	}
	p.conn = conn
	channel, err := conn.Channel()
	if err == nil {
		err = channel.Confirm(false)
	}
	if err != nil {
		return err
	}
	p.channel, p.declared = channel, map[string]bool{}
	p.returns = channel.NotifyReturn(make(chan amqp.Return, 1))
	return nil
}

func (p *publisher) reset() {
	if p.conn != nil {
		closeConnection(p.conn)
	}
	p.conn, p.channel, p.returns = nil, nil, nil
}

func (p *publisher) close() {
	p.turn <- struct{}{}
	defer func() { <-p.turn }()
	p.reset()
	p.closed = true
}
