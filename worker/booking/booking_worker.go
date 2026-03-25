// worker/booking_worker.go
package main

import (
	"encoding/json"
	"log"
	"mini-booking/common"
	"time"
)

func main() {
	conn := common.Connect()
	ch, _ := conn.Channel()

	q, err := ch.QueueDeclare(
		"booking_queue",
		true,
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
		false,
		false,
		false,
		false,
		nil,
	)

	forever := make(chan bool)

	go func() {
		for d := range msgs {
			var job common.BookingJob
			json.Unmarshal(d.Body, &job)

			log.Println("Processing booking:",
				job.UserID, job.TrainID, job.Seat)

			// simulate DB + business logic
			time.Sleep(3 * time.Second)

			log.Println("Booking completed for seat:", job.Seat)

			d.Ack(false)
		}
	}()

	log.Println("Booking worker started...")
	<-forever
}
