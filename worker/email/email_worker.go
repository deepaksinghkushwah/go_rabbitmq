// worker/main.go
package main

import (
	"encoding/json"
	"log"
	"mini-booking/common"
	"time"
)

type Job struct {
	Email string
	Body  string
}

func main() {
	conn := common.Connect()
	defer conn.Close()

	ch, _ := conn.Channel()
	defer ch.Close()

	q, err := ch.QueueDeclare(
		"email_queue",
		true, // durable
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}

	msgs, _ := ch.Consume(
		q.Name,
		"",
		false, // manual ack
		false,
		false,
		false,
		nil,
	)

	forever := make(chan bool)

	go func() {
		for d := range msgs {
			var job Job
			json.Unmarshal(d.Body, &job)

			log.Println("Processing:", job.Email)

			// simulate work
			time.Sleep(3 * time.Second)

			log.Println("Done:", job.Email)

			d.Ack(false) // acknowledge
		}
	}()

	log.Println("Worker started...")
	<-forever
}
