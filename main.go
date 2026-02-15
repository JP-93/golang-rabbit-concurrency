package main

import (
	"context"
	"fmt"
	"go-rabbit/internal/config"
	"go-rabbit/internal/rabbitmq"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {

	cfg := config.Load()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mq, err := rabbitmq.NewRabbitMQ(&cfg.RabbitMQ)
	if err != nil {
		fmt.Printf("Error initializing RabbitMQ: %v\n", err)
		return
	}

	workerPool := rabbitmq.NewWorkerPool(ctx, 10)
	workerPool.Start()
	defer workerPool.Stop()

	if err := mq.Consumer(ctx, workerPool); err != nil {
		log.Fatalf("Error starting consumer: %v", err)
	}

	go func() {
		for result := range workerPool.JobResults() {
			if result.Status == "processed" {
				if err := mq.Publish(result); err != nil {
					log.Printf("Error publishing result: %v", err)
				}
			} else {
				log.Printf("Job %s failed with status: %s", result.TaskID, result.Status)
			}
		}
	}()

	log.Println("Worker pool started. Press Ctrl+C to stop")

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down gracefully...")
	cancel()

}
