package main

import (
	"log"

	"github.com/adhyttungga/go-rabbitmq-os/services/order-service/internal/server"
	"github.com/adhyttungga/go-rabbitmq-os/services/order-service/pkg/config"
)

func main() {
	log.Println("Starting server...")

	// Initialize Logger
	appLogger := config.NewApiLogger(&config.Cfg)
	appLogger.InitLogger()
	appLogger.Infof(
		"app_version: %s, log_level: %s, mode: %s, ssl: %v",
		config.Cfg.Server.Version,
		config.Cfg.Logger.Level,
		config.Cfg.Server.Mode,
		config.Cfg.Server.Ssl,
	)

	// Initialize RabbitMQ connection
	amqpConn, err := config.NewRabbitMQConn()
	if err != nil {
		appLogger.Fatal(err)
	}
	defer amqpConn.Close()

	// Initialize PostgreSQL connection
	db, err := config.NewPGDB()
	if err != nil {
		appLogger.Fatalf("failed to connect with PostgreSQL: %v", err)
	}
	defer db.Close()

	s := server.NewServer(db, amqpConn, appLogger)
	appLogger.Fatal(s.Run())
}
