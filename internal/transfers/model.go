package transfers

import (
	"errors"
	"time"
)

var (
	ErrNoPatient = errors.New("patient not found")
	ErrNotFound  = errors.New("transfer not found or already handled")
)

type Transfer struct {
	ID            string     `json:"id"`
	Status        string     `json:"status"`
	PatientName   string     `json:"patient_name"`
	NetworkID     string     `json:"network_id"`
	From          string     `json:"from_hospital"`
	To            string     `json:"to_hospital"`
	AppointmentID *string    `json:"appointment_id"`
	RespondBy     *time.Time `json:"respond_by"`
	DeclineReason *string    `json:"decline_reason"`
	CreatedAt     time.Time  `json:"created_at"`
}

type Holder struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Entries int    `json:"entries"`
}

type Check struct {
	HasRecordsHere bool     `json:"has_records_here"`
	OtherHospitals []Holder `json:"other_hospitals"`
}

type DeclineRequest struct {
	Reason string `json:"reason" binding:"required,max=300"`
}
