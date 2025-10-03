package config

import (
	"fmt"

	"github.com/streadway/amqp"
)

func NewRabbitMQConn() (*amqp.Connection, error) {
	connAddr := fmt.Sprintf(
		"amqp://%s:%s@%s:%s/",
		Cfg.RabbitMQ.User,
		Cfg.RabbitMQ.Password,
		Cfg.RabbitMQ.Host,
		Cfg.RabbitMQ.Port,
	)

	return amqp.Dial(connAddr)
}
