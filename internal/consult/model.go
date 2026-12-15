package consult

import (
	"time"
)

type Visit struct {
	IsDoctor   bool
	IsPatient  bool
	Status     string
	MeetingURL *string
	Phone      *string
}

type MessageRequest struct {
	Body string `json:"body" binding:"required,max=2000"`
}

type Message struct {
	ID        string     `json:"id"`
	From      string     `json:"from"`
	Body      string     `json:"body"`
	CreatedAt time.Time  `json:"created_at"`
	ReadAt    *time.Time `json:"read_at"`
}
