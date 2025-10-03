package config

import (
	"fmt"
	"log"
	"time"

	"github.com/spf13/viper"
)

type RabbitMQConfig struct {
	Host           string `mapstructure:"host"`
	Port           string `mapstructure:"port"`
	User           string `mapstructure:"user"`
	Password       string `mapstructure:"password"`
	Exchange       string `mapstructure:"exchange"`
	Queue          string `mapstructure:"queue"`
	WorkerPoolSize int    `mapstructure:"worker_pool_size"`
}

type PostgresConfig struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Database string `mapstructure:"database"`
	Ssl      bool   `mapstructure:"ssl"`
	Driver   string `mapstructure:"driver"`
}

type LoggerConfig struct {
	Development       bool   `mapstructure:"development"`
	DisableCaller     bool   `mapstructure:"disable_caller"`
	DisableStacktrace bool   `mapstructure:"disable_stacktrace"`
	Encoding          string `mapstructure:"encoding"`
	Level             string `mapstructure:"level"`
}

type ServerConfig struct {
	Version           string        `mapstructure:"version"`
	Port              string        `mapstructure:"port"`
	PProfPort         string        `mapstructure:"p_prof_port"`
	Mode              string        `mapstructure:"mode"`
	ReadTimeout       time.Duration `mapstructure:"read_timeout"`
	WriteTimeout      time.Duration `mapstructure:"write_timeout"`
	Ssl               bool          `mapstructure:"ssl"`
	CtxDefaultTimeout time.Duration `mapstructure:"ctx_default_timeout"`
	Csrf              bool          `mapstructure:"csrf"`
	Debug             bool          `mapstructure:"debug"`
	MaxConnectionIdle time.Duration `mapstructure:"max_connection_idle"`
	Timeout           time.Duration `mapstructure:"timeout"`
	MaxConnectionAge  time.Duration `mapstructure:"max_connection_age"`
	Time              time.Duration `mapstructure:"time"`
}

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	RabbitMQ RabbitMQConfig `mapstructure:"rabbitmq"`
	Postgres PostgresConfig `mapstructure:"postgres"`
	Logger   LoggerConfig   `mapstructure:"logger"`
}

var Cfg Config

func init() {
	if err := loadConfig(); err != nil {
		log.Fatal("failed to load config")
	}

}

func loadConfig() error {
	viper.SetConfigType("yaml")         // Set Configuration file format
	viper.SetConfigName("config-local") // Set Configuration file name
	// viper.SetConfigName("config-docker")
	viper.AddConfigPath(".") // Search for config file in current directory

	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("error reading config file: %v", err)
	}

	if err := viper.Unmarshal(&Cfg); err != nil {
		return fmt.Errorf("error unmarshaling config: %v", err)
	}

	return nil
}
