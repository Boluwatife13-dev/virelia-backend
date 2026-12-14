package prescriptions

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrNoPatient   = errors.New("patient not found")
	ErrNotTreating = errors.New("you are not treating this patient")
	ErrNotFound    = errors.New("prescription not found or not active")
	ErrDuplicate   = errors.New("this allergy is already recorded")
)

type AllergyError struct {
	Matches []string
}

func (e *AllergyError) Error() string {
	return "patient is allergic to " +
		strings.Join(e.Matches, ", ") +
		". Add allergy_override with a reason to continue"
}

type Doctor struct {
	ID         string
	FacilityID string
}

type Allergy struct {
	ID        string    `json:"id"`
	Substance string    `json:"substance"`
	Reaction  *string   `json:"reaction"`
	Severity  string    `json:"severity"`
	CreatedAt time.Time `json:"created_at"`
}

type AllergyRequest struct {
	Substance string `json:"substance" binding:"required,max=100"`
	Reaction  string `json:"reaction" binding:"max=200"`
	Severity  string `json:"severity" binding:"required,oneof=mild moderate severe"`
}

type Item struct {
	DrugName     string  `json:"drug_name" binding:"required,max=100"`
	Dose         string  `json:"dose" binding:"required,max=50"`
	Frequency    string  `json:"frequency" binding:"required,max=50"`
	DurationDays int     `json:"duration_days" binding:"required,min=1,max=365"`
	Instructions *string `json:"instructions" binding:"omitempty,max=200"`
}

type PrescribeRequest struct {
	PatientNetworkID string `json:"patient_network_id" binding:"required"`
	AppointmentID    string `json:"appointment_id" binding:"omitempty,uuid"`
	Notes            string `json:"notes" binding:"max=500"`
	AllergyOverride  string `json:"allergy_override" binding:"max=300"`
	Items            []Item `json:"items" binding:"required,min=1,max=20,dive"`
}

type CancelRequest struct {
	Reason string `json:"reason" binding:"required,max=300"`
}

type Prescription struct {
	ID          string     `json:"id"`
	Status      string     `json:"status"`
	DoctorName  string     `json:"doctor_name"`
	Hospital    string     `json:"hospital"`
	Notes       *string    `json:"notes"`
	EndsOn      time.Time  `json:"ends_on"`
	CreatedAt   time.Time  `json:"created_at"`
	DispensedAt *time.Time `json:"dispensed_at"`
	Items       []Item     `json:"items"`
}