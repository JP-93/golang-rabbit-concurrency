package rabbitmq

import (
	"context"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
)

type ChannelInterface interface {
	QueueDeclare(name string, durable, autoDelete, exclusive, noWait bool, args amqp.Table) (amqp.Queue, error)
	Publish(exchange, key string, mandatory, immediate bool, msg amqp.Publishing) error
	Consume(queue, consumer string, autoAck, exclusive, noLocal, noWait bool, args amqp.Table) (<-chan amqp.Delivery, error)
	Qos(prefetchCount, prefetchSize int, global bool) error
	Close() error
}

type Job struct {
	TaskID           string `json:"task_id"`
	Payload          string `json:"payload"`
	ProcessingTimeMs int    `json:"processing_time_ms"`
}

type JobResult struct {
	TaskID      string `json:"task_id"`
	Status      string `json:"status"`
	ProcessedAt string `json:"processed_at"`
}

type RabbitMQSource struct {
	Connection   *amqp.Connection
	Channel      ChannelInterface
	QueueInName  string
	QueueOutName string
}

type WorkrPool struct {
	maxWorkers int
	jobs       chan Job
	results    chan JobResult
	wg         sync.WaitGroup
	ctx        context.Context
	cancel     context.CancelFunc
}
