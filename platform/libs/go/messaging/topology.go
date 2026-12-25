package messaging

import (
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	dialTimeout = 3 * time.Second
	heartbeat   = 10 * time.Second
	closeGrace  = time.Second
	// deadTTL limits how long a command nobody could process keeps the personal data it carries.
	deadTTL = 7 * 24 * time.Hour
)

// retrySuffixes name the delay queues, in the order a failing message goes through them.
var retrySuffixes = [3]string{".retry.1s", ".retry.5s", ".retry.30s"}

func commandQueue(service string) string { return service + ".commands" }

// declare creates the queues of a service. Publishers and consumers declare them with the same
// arguments, so it does not matter which starts first.
func declare(ch *amqp.Channel, service string) error {
	queue := commandQueue(service)
	// deadLetter keeps a message in the source queue until the target has confirmed it.
	deadLetter := func(target string) amqp.Table {
		return amqp.Table{
			amqp.QueueTypeArg:        amqp.QueueTypeQuorum,
			"x-dead-letter-exchange": "", "x-dead-letter-routing-key": target,
			"x-dead-letter-strategy": "at-least-once", "x-overflow": "reject-publish",
		}
	}
	arguments := map[string]amqp.Table{
		queue:           deadLetter(queue + ".dead"),
		queue + ".dead": {amqp.QueueTypeArg: amqp.QueueTypeQuorum, amqp.QueueMessageTTLArg: deadTTL.Milliseconds()},
	}
	for _, suffix := range retrySuffixes {
		arguments[queue+suffix] = deadLetter(queue)
	}
	for name, args := range arguments {
		if _, err := ch.QueueDeclare(name, true, false, false, false, args); err != nil {
			return fmt.Errorf("declare %s: %w", name, err)
		}
	}
	return nil
}

func dial(url string) (*amqp.Connection, error) {
	return amqp.DialConfig(url, amqp.Config{Heartbeat: heartbeat, Dial: amqp.DefaultDial(dialTimeout)})
}

// closeConnection gives up on the broker's goodbye after a moment.
func closeConnection(conn *amqp.Connection) { _ = conn.CloseDeadline(time.Now().Add(closeGrace)) }
