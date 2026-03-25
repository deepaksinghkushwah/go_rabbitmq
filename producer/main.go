package main

import (
	"encoding/json"
	"log"
	"mini-booking/common"

	"github.com/rabbitmq/amqp091-go"
)

type Job struct {
	Email string
	Body  string
}

func main() {
	conn := common.Connect()
	defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		panic(err)
	}
	defer ch.Close()
	q, err := ch.QueueDeclare("email_queue", true, false, false, false, nil)
	if err != nil {
		panic(err)
	}
	job := Job{
		Email: "deepak@localhost.com",
		Body:  "Welcome to Mini Booking!",
	}
	body, err := json.Marshal(job)
	if err != nil {
		panic(err)
	}

	for range 50 {

		err = ch.Publish(
			"",
			q.Name,
			false,
			false,
			amqp091.Publishing{
				ContentType:  "application/json",
				Body:         body,
				DeliveryMode: amqp091.Persistent,
			},
		)
		if err != nil {
			panic(err)
		}
	}
	log.Println("Job sent!")
}
