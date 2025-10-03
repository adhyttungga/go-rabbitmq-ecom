package server

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	delivery "github.com/adhyttungga/go-rabbitmq-os/services/order-service/api/v1"
	"github.com/adhyttungga/go-rabbitmq-os/services/order-service/internal/rabbitmq"
	"github.com/adhyttungga/go-rabbitmq-os/services/order-service/internal/repository"
	"github.com/adhyttungga/go-rabbitmq-os/services/order-service/internal/usecase"
	"github.com/adhyttungga/go-rabbitmq-os/services/order-service/pkg/config"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/streadway/amqp"
)

type Server struct {
	db       *sqlx.DB
	amqpConn *amqp.Connection
	logger   config.Logger
}

func NewServer(db *sqlx.DB, amqpConn *amqp.Connection, logger config.Logger) *Server {
	return &Server{
		db:       db,
		amqpConn: amqpConn,
		logger:   logger,
	}
}

func (s *Server) Run() error {
	// Initialize new order publisher
	op, err := rabbitmq.NewOrderPublisher(s.amqpConn, s.logger)
	if err != nil {
		return err
	}
	defer op.CloseCh()
	s.logger.Info("Order publisher initialize successfully")
	// Initialize new order repository
	repo := repository.NewOrderRepository(s.db)
	// Initialize new order usecase
	uc := usecase.NewOrderUsecae(repo, op)
	// Initialize new order consumer
	oc := delivery.NewOrderConsumer(s.amqpConn, uc, s.logger)
	// Initialize new order delivery
	od := delivery.NewOrderDelivery(uc)

	ctx, cancel := context.WithCancel(context.Background())

	router := gin.Default()
	router.POST("/api/v1/order", od.CreateOrder)

	go func() {
		if err := router.Run(":" + config.Cfg.Server.Port); err != nil {
			s.logger.Errorf("router failed to serve and listern: %v", err)
			cancel()
		}
	}()

	go func() {
		if err := oc.StartConsumer(); err != nil {
			s.logger.Errorf("failed to start consumer: %v", err)
			cancel()
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	select {
	case v := <-quit:
		s.logger.Errorf("signal.Notify: %v", v)
	case done := <-ctx.Done():
		s.logger.Errorf("ctx.Done: %v", done)
	}

	s.logger.Info("Server exited properly")
	return nil
}
