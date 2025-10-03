package config

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
)

const (
	maxOpenConns    = 60
	connMaxLifeTime = 120
	maxIdleConns    = 30
	connMaxIdleTime = 20
)

func NewPGDB() (*sqlx.DB, error) {
	sslMode := "disable"
	if Cfg.Postgres.Ssl {
		sslMode = "enable"
	}
	dsn := fmt.Sprintf("host=%s port=%s user=%s dbname=%s sslmode=%s password=%s",
		Cfg.Postgres.Host,
		Cfg.Postgres.Port,
		Cfg.Postgres.User,
		Cfg.Postgres.Database,
		sslMode,
		Cfg.Postgres.Password,
	)

	db, err := sqlx.Connect(Cfg.Postgres.Driver, dsn)
	if err != nil {
		log.Printf("unable to make connection to PostgreSQL: %v", err)
		return nil, errors.Join(err, errors.New("sqlx.Connect"))
	}

	db.SetMaxOpenConns(maxOpenConns)
	db.SetConnMaxLifetime(connMaxLifeTime * time.Second)
	db.SetMaxIdleConns(maxIdleConns)
	db.SetConnMaxIdleTime(connMaxIdleTime * time.Second)

	if err := db.Ping(); err != nil {
		return nil, errors.Join(err, errors.New("db.Ping"))
	}

	return db, nil
}
