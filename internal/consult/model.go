package consult

import (
    "errors"
    "time"
)

var (
    ErrNotFound  = errors.New("appointment not found")
    ErrClosed    = errors.New("this appointment is closed for messages")
    ErrNotDoctor = errors.New("only the doctor can start a video call")
    ErrNoVideo   = errors.New("no video call has been started yet")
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