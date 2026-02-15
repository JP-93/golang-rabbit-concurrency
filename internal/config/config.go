package config

import (

	"os"

	"github.com/joho/godotenv"
	logger "github.com/sirupsen/logrus"
)

type Config struct {
	RabbitMQ RabbitMQConfig
}

type RabbitMQConfig struct {
	QueueInName  string
	QueueOutName string
	RabbitMQURL  string
}

func Load() *Config {

	return &Config{
		RabbitMQ: RabbitMQConfig{
			QueueInName:  getEnv("QUEUE_IN_NAME"),
			QueueOutName: getEnv("QUEUE_OUT_NAME"),
			RabbitMQURL:  getEnv("RABBITMQ_URL"),
		},
	}
}

func getEnv(key string) string {

	logger.Info("Carregando variáveis de ambiente do arquivo .env")

	if err := godotenv.Load(".env"); err != nil {
		logger.Fatal("loadEnv: ", err)
	}
	if value := os.Getenv(key); value != "" {
		return value
	}
	return ""
}
