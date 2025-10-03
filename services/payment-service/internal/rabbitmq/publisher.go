package rabbitmq

const (
	updateOrderRK = "update-order"

	publishMandatory = false
	publishImmediate = false
)

type PaymentPublisher struct {
	ch *amqp.Channel
	logger config.Logger
}

func NewPaymentPublisher(logger config.Logger) (*PaymentPublisher, error) {
	amqpConn, err:=config.NewRabbitMQConn(config.Cfg)
	if err != nil {
		return nil, err
	}

	amqpCh, err:=amqpConn.Channel()
	if err!= nil{
		return nil, err
	}

	return &PaymentPublisher{ch: amqpCh, logger:logger}, nil
}

func (p *PaymentPublisher) Publish(body []byte) error {	
	p.logger.Infof("Publishing message exchange: %s, routing_key: %s",config.Cfg.RabbitMQ.Exchange, updateOrderRK)

	if err:=p.ch.Publish(
		config.Cfg.RabbitMQ.Exchange,
		updateOrderRK,
		publishMandatory,
		publishImmediate,
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			MessageId: uuid.New().string(),
			Timestamp: time.Now(),
			Body: body,
		},
	);err!=nil{
		return errors.Join(err, errors.New("ch.Publisher")
	}

	return nil
}

func (p *PaymentPublisher) CloseCh() {
	if err:=p.ch.Close();err!=nil{
		p.logger.Errorf("failed to close channel: %v", errors.Join(err, errors.New("ch.Close")
	}
}
