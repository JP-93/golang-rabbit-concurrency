package rabbitmq

import (
	"fmt"
	"go-rabbit/internal/config"

	amqp "github.com/rabbitmq/amqp091-go"
)

func NewRabbitMQ(cfg *config.RabbitMQConfig) (*RabbitMQSource, error) {
	conn, err := amqp.Dial(cfg.RabbitMQURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	return &RabbitMQSource{
		Connection:   conn,
		Channel:      ch,
		QueueInName:  cfg.QueueInName,
		QueueOutName: cfg.QueueOutName,
	}, nil
}
