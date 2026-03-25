package main

import (
	"encoding/json"
	"log"
	"mini-booking/common"
	"net/http"

	"github.com/rabbitmq/amqp091-go"
)

type EmailRequest struct {
	Email string `json:"email"`
	Body  string `json:"body"`
}

var ch *amqp091.Channel
var emailQueue = "email_queue"
var bookingQueue = "booking_queue"

func SendEmailHandler(w http.ResponseWriter, r *http.Request) {
	var req EmailRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	body, err := json.Marshal(req)
	if err != nil {
		http.Error(w, "Error creating job", http.StatusInternalServerError)
		return
	}

	err = ch.Publish(
		"",
		emailQueue,
		false,
		false,
		amqp091.Publishing{
			ContentType:  "application/json",
			Body:         body,
			DeliveryMode: amqp091.Persistent,
		},
	)
	if err != nil {
		http.Error(w, "Error sending job", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte("Email job sent!"))
}

func BookTicketHandler(w http.ResponseWriter, r *http.Request) {
	// Similar to SendEmailHandler but for booking jobs
	var req common.BookingJob
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	body, err := json.Marshal(req)
	if err != nil {
		http.Error(w, "Error creating job", http.StatusInternalServerError)
		return
	}

	err = ch.Publish(
		"",
		bookingQueue,
		false,
		false,
		amqp091.Publishing{
			ContentType:  "application/json",
			Body:         body,
			DeliveryMode: amqp091.Persistent,
		},
	)
	if err != nil {
		http.Error(w, "Error sending job", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte("Booking job sent!"))
}

func main() {
	conn := common.Connect()
	defer conn.Close()

	var err error
	ch, err = conn.Channel()
	if err != nil {
		panic(err)
	}
	defer ch.Close()

	_, err = ch.QueueDeclare(emailQueue, true, false, false, false, nil)
	if err != nil {
		panic(err)
	}
	_, err = ch.QueueDeclare(bookingQueue, true, false, false, false, nil)
	if err != nil {
		panic(err)
	}

	http.HandleFunc("/send-email", SendEmailHandler)
	http.HandleFunc("/book-ticket", BookTicketHandler)
	log.Println("API running on :8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server error:", err)
	}

}
