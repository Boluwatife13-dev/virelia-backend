package care

import (
	"time"
)

type Staff struct {
	ID         string
	FacilityID string
}

type ImmunisationRequest struct {
	Vaccine string `json:"vaccine" binding:"required,max=100"`
	Dose    int    `json:"dose_number" binding:"required,min=1,max=10"`
	GivenOn string `json:"given_on" binding:"required,datetime=2006-01-02"`
	BatchNo string `json:"batch_no" binding:"max=50"`
	NextDue string `json:"next_due" binding:"omitempty,datetime=2006-01-02"`
}

type Immunisation struct {
	ID        string     `json:"id"`
	Vaccine   string     `json:"vaccine"`
	Dose      int32      `json:"dose_number"`
	GivenOn   time.Time  `json:"given_on"`
	BatchNo   *string    `json:"batch_no"`
	NextDue   *time.Time `json:"next_due"`
	Hospital  string     `json:"hospital"`
	CreatedAt time.Time  `json:"created_at"`
}

type RatingRequest struct {
	Stars   int    `json:"stars" binding:"required,min=1,max=5"`
	Comment string `json:"comment" binding:"max=500"`
}

type DoctorRating struct {
	DoctorID string  `json:"doctor_id"`
	Name     string  `json:"name"`
	Average  float64 `json:"average"`
	Count    int64   `json:"count"`
}

type DisputeRequest struct {
	Reason string `json:"reason" binding:"required,min=5,max=1000"`
}

type HandleRequest struct {
	Status   string `json:"status" binding:"required,oneof=resolved rejected"`
	Response string `json:"response" binding:"required,max=1000"`
}

type Dispute struct {
	ID          string     `json:"id"`
	EntryID     string     `json:"entry_id"`
	EntryKind   string     `json:"entry_kind"`
	PatientName string     `json:"patient_name"`
	NetworkID   string     `json:"network_id"`
	Reason      string     `json:"reason"`
	Status      string     `json:"status"`
	Response    *string    `json:"response"`
	CreatedAt   time.Time  `json:"created_at"`
	HandledAt   *time.Time `json:"handled_at"`
}
