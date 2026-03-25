package common

import (
	"log"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

func Connect() *amqp091.Connection {
	var conn *amqp091.Connection
	var err error

	url := "amqp://guest:guest@rabbitmq:5672/"

	for i := 0; i < 10; i++ {
		log.Printf("Attempting RabbitMQ connection (attempt %d/10)...\n", i+1)
		conn, err = amqp091.Dial(url)
		if err == nil {
			log.Println("Successfully connected to RabbitMQ")
			return conn
		}

		log.Printf("Connection failed: %v. Retrying in 2 seconds...\n", err)
		time.Sleep(2 * time.Second)
	}

	log.Fatalf("Failed to connect to RabbitMQ after 10 retries. Last error: %v\n", err)
	return nil
}
