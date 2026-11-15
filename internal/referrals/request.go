package referrals

import "time"

type CreateRequest struct {
	PatientNetworkID string `json:"patient_network_id" binding:"required"`
	ToFacilityID     string `json:"to_facility_id" binding:"required,uuid"`
	Specialty        string `json:"specialty" binding:"required,max=100"`
	Urgency          string `json:"urgency" binding:"required,oneof=urgent routine"`
	Reason           string `json:"reason" binding:"required,max=500"`
	Question         string `json:"question" binding:"max=500"`
}

type AnswerRequest struct {
	Decision     string `json:"decision" binding:"required,oneof=granted refused"`
	ShareRecords bool   `json:"share_records"`
}

type DeskAnswerRequest struct {
	AnswerRequest

	WitnessName   string `json:"witness_name" binding:"required,max=100"`
	FormReference string `json:"form_reference" binding:"required,max=50"`
}

type SendRequest struct {
	PatientNetworkID string `json:"patient_network_id" binding:"required"`
}

type AcceptRequest struct {
	DoctorID string    `json:"doctor_id" binding:"required,uuid"`
	StartsAt time.Time `json:"starts_at" binding:"required"`
}

type DeclineRequest struct {
	Reason string `json:"reason" binding:"required,max=300"`
}
