// Package rabbitmq implements github.com/promovaweb/go-sdk/queue.Queue
// backed by RabbitMQ (AMQP 0-9-1) with persistent messages, TTL-based retry
// routing, and a dead-letter queue.
package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	amqp091 "github.com/rabbitmq/amqp091-go"
)

// Channel abstracts the subset of AMQP 0-9-1 channel operations required by Store,
// allowing deterministic offline testing without a live RabbitMQ broker.
type Channel interface {
	ExchangeDeclare(name, kind string, durable, autoDelete, internal, noWait bool, args amqp091.Table) error
	QueueDeclare(name string, durable, autoDelete, exclusive, noWait bool, args amqp091.Table) (amqp091.Queue, error)
	QueueBind(name, key, exchange string, noWait bool, args amqp091.Table) error
	PublishWithContext(ctx context.Context, exchange, key string, mandatory, immediate bool, msg amqp091.Publishing) error
	Get(queue string, autoAck bool) (msg amqp091.Delivery, ok bool, err error)
	Ack(tag uint64, multiple bool) error
	Nack(tag uint64, multiple, requeue bool) error
	Close() error
}

// AMQPChannel adapts a real *amqp091.Channel to the Channel interface.
type AMQPChannel struct {
	ch *amqp091.Channel
}

var _ Channel = (*AMQPChannel)(nil)

// NewAMQPChannel wraps an *amqp091.Channel as a Channel.
// Returns nil if ch is nil.
func NewAMQPChannel(ch *amqp091.Channel) Channel {
	if ch == nil {
		return nil
	}
	return &AMQPChannel{ch: ch}
}

func (a *AMQPChannel) ExchangeDeclare(name, kind string, durable, autoDelete, internal, noWait bool, args amqp091.Table) error {
	return a.ch.ExchangeDeclare(name, kind, durable, autoDelete, internal, noWait, args)
}

func (a *AMQPChannel) QueueDeclare(name string, durable, autoDelete, exclusive, noWait bool, args amqp091.Table) (amqp091.Queue, error) {
	return a.ch.QueueDeclare(name, durable, autoDelete, exclusive, noWait, args)
}

func (a *AMQPChannel) QueueBind(name, key, exchange string, noWait bool, args amqp091.Table) error {
	return a.ch.QueueBind(name, key, exchange, noWait, args)
}

func (a *AMQPChannel) PublishWithContext(ctx context.Context, exchange, key string, mandatory, immediate bool, msg amqp091.Publishing) error {
	return a.ch.PublishWithContext(ctx, exchange, key, mandatory, immediate, msg)
}

func (a *AMQPChannel) Get(queue string, autoAck bool) (amqp091.Delivery, bool, error) {
	return a.ch.Get(queue, autoAck)
}

func (a *AMQPChannel) Ack(tag uint64, multiple bool) error {
	return a.ch.Ack(tag, multiple)
}

func (a *AMQPChannel) Nack(tag uint64, multiple, requeue bool) error {
	return a.ch.Nack(tag, multiple, requeue)
}

func (a *AMQPChannel) Close() error {
	return a.ch.Close()
}

// Dial connects to a RabbitMQ broker at url, opens an AMQP channel, and
// constructs a Store with the provided options. The returned close function
// closes both the channel and the underlying AMQP connection and is safe to
// call multiple times.
func Dial(url string, opts ...Option) (*Store, func() error, error) {
	if strings.TrimSpace(url) == "" {
		return nil, nil, ErrEmptyURL
	}

	conn, err := amqp091.Dial(url)
	if err != nil {
		return nil, nil, fmt.Errorf("rabbitmq: dial: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, nil, fmt.Errorf("rabbitmq: open channel: %w", err)
	}

	store, err := New(NewAMQPChannel(ch), opts...)
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, nil, err
	}

	var closeOnce sync.Once
	var closeErr error
	closeFn := func() error {
		closeOnce.Do(func() {
			closeErr = errors.Join(ch.Close(), conn.Close())
		})
		return closeErr
	}

	return store, closeFn, nil
}
