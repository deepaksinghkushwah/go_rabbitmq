package common

type EmailJob struct {
	Email string `json:"email"`
	Body  string `json:"body"`
}

type BookingJob struct {
	UserID  int    `json:"user_id"`
	TrainID int    `json:"train_id"`
	Seat    string `json:"seat"`
}
