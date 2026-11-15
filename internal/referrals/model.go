package referrals

import (
	"errors"
	"time"
)

var (
	ErrNoPatient    = errors.New("patient or hospital not found, or not your patient")
	ErrNotFound     = errors.New("referral not found or already handled")
	ErrSameHospital = errors.New("you cannot refer to your own hospital")
	ErrWrongPatient = errors.New("network ID does not match this referral")
)

type Referral struct {
	ID            string     `json:"id"`
	Status        string     `json:"status"`
	PatientName   string     `json:"patient_name"`
	NetworkID     string     `json:"network_id"`
	DoctorName    string     `json:"doctor_name"`
	From          string     `json:"from_hospital"`
	To            string     `json:"to_hospital"`
	Specialty     string     `json:"specialty"`
	Urgency       string     `json:"urgency"`
	Reason        string     `json:"reason"`
	Question      *string    `json:"question"`
	ShareRecords  bool       `json:"share_records"`
	RespondBy     *time.Time `json:"respond_by"`
	DeclineReason *string    `json:"decline_reason"`
	AppointmentID *string    `json:"appointment_id"`
	CreatedAt     time.Time  `json:"created_at"`
}
