package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

func (r *RabbitMQSource) Publish(result interface{}) error {

	q, err := r.Channel.QueueDeclare(
		r.QueueOutName,
		true,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	body, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("failed to marshal result: %w", err)
	}

	err = r.Channel.Publish(
		"",
		q.Name,
		false,
		false,
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         body,
		},
	)
	if err != nil {
		return fmt.Errorf("failed to publish result: %w", err)
	}

	return nil

}

func (r *RabbitMQSource) Consumer(ctx context.Context, workerPool *WorkrPool) error {
	q, err := r.Channel.QueueDeclare(
		r.QueueInName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	err = r.Channel.Qos(
		1,
		0,
		false,
	)
	if err != nil {
		return fmt.Errorf("failed to set QoS: %w", err)
	}

	msgs, err := r.Channel.Consume(
		q.Name,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to register consumer: %w", err)
	}

	log.Printf("Waiting for messages on queue: %s", r.QueueInName)

	go func() {
		for {
			select {
			case <-ctx.Done():
				log.Println("Consumer stopped")
				return
			case msg, ok := <-msgs:
				if !ok {
					log.Println("Messages channel closed")
					return
				}

				var job Job
				if err := json.Unmarshal(msg.Body, &job); err != nil {
					log.Printf("Error parsing message: %v", err)
					msg.Nack(false, true)
					continue
				}
				if job.Payload == "" {
					log.Printf("Invalid job payload: %s", string(msg.Body))
					msg.Nack(false, false)
					continue
				}
				workerPool.SubmitJob(job)
				msg.Ack(false)
			}
		}
	}()

	return nil
}
