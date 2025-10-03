package rabbitmq

import (
	"errors"
	"time"

	"github.com/adhyttungga/go-rabbitmq-os/services/order-service/pkg/config"
	"github.com/google/uuid"
	"github.com/streadway/amqp"
)

const (
	createOrderRoutingKey = "create-order"

	publishMandatory = false
	publishImmediate = false
)

type OrderPublisher interface {
	Publish(
		body []byte,
		// contentType string,
	) error
}

type OrderPublisherImpl struct {
	ch     *amqp.Channel
	logger config.Logger
}

func NewOrderPublisher(
	conn *amqp.Connection,
	logger config.Logger,
) (*OrderPublisherImpl, error) {
	amqpCh, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	return &OrderPublisherImpl{
		ch:     amqpCh,
		logger: logger,
	}, nil
}

func (p *OrderPublisherImpl) Publish(
	body []byte,
	// contentType string,
) error {
	p.logger.Infof("Publishing message exchange: %s, routing_key: %s", config.Cfg.RabbitMQ.Exchange, createOrderRoutingKey)

	if err := p.ch.Publish(
		config.Cfg.RabbitMQ.Exchange,
		createOrderRoutingKey,
		publishMandatory,
		publishImmediate,
		amqp.Publishing{
			// ContentType:  contentType, // Properties and Headers are optional
			DeliveryMode: amqp.Persistent,
			MessageId:    uuid.New().String(),
			Timestamp:    time.Now(),
			Body:         body,
		},
	); err != nil {
		return errors.Join(err, errors.New("ch.Publish"))
	}

	return nil
}

func (p *OrderPublisherImpl) CloseCh() {
	if err := p.ch.Close(); err != nil {
		p.logger.Errorf("failed to close channel: %v", errors.Join(err, errors.New("OrderPublisher.CloseCh")))
	}
}
