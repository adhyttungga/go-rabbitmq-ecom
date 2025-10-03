package delivery

import (
	"context"
	"errors"

	"github.com/adhyttungga/go-rabbitmq-os/services/order-service/internal/usecase"
	"github.com/adhyttungga/go-rabbitmq-os/services/order-service/pkg/config"
	"github.com/streadway/amqp"
)

const (
	consumerTag      = "update-order"
	consumeAutoAck   = false
	consumeExclusive = false
	consumeNoLocal   = false
	consumeNoWait    = false
)

type OrderConsumer interface {
	StartConsumer() error
}

type OrderConsumerImpl struct {
	conn   *amqp.Connection
	uc     usecase.OrderUsecase
	logger config.Logger
}

func NewOrderConsumer(
	conn *amqp.Connection,
	uc usecase.OrderUsecase,
	logger config.Logger,
) *OrderConsumerImpl {
	return &OrderConsumerImpl{
		conn:   conn,
		uc:     uc,
		logger: logger,
	}
}

func (c *OrderConsumerImpl) worker(ctx context.Context, msgs <-chan amqp.Delivery) {
	for delivery := range msgs {
		c.logger.Infof("processDeliveries deliveyTag:%v", delivery.DeliveryTag)

		if err := c.uc.UpdateOrder(ctx, delivery.Body); err != nil {
			if err := delivery.Reject(false); err != nil {
				c.logger.Errorf("error delivery.Reject: %v", err)
			}
			c.logger.Errorf("failed to process delivery: %v", err)
		} else {
			if err := delivery.Ack(false); err != nil {
				c.logger.Errorf("failed to acknowledge delivery: %v", err)
			}
		}
	}
}

func (c *OrderConsumerImpl) StartConsumer() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch, err := c.conn.Channel()
	if err != nil {
		return errors.Join(err, errors.New("conn.Channel"))
	}
	defer ch.Close()

	deliveries, err := ch.Consume(
		config.Cfg.RabbitMQ.Queue,
		consumerTag,
		consumeAutoAck,
		consumeExclusive,
		consumeNoLocal,
		consumeNoWait,
		nil,
	)
	if err != nil {
		return errors.Join(err, errors.New("ch.Consume"))
	}

	for i := 0; i < config.Cfg.RabbitMQ.WorkerPoolSize; i++ {
		go c.worker(ctx, deliveries)
	}

	chanErr := <-ch.NotifyClose(make(chan *amqp.Error))
	c.logger.Errorf("ch.NotifyClose: %v", chanErr)
	return chanErr
}
