package labs

import (
    "errors"
    "time"
)

var (
    ErrNoPatient   = errors.New("patient not found")
    ErrNotTreating = errors.New("you are not treating this patient")
    ErrNotFound    = errors.New("lab order not found or already done")
)

type Staff struct {
    ID         string
    FacilityID string
}

type OrderRequest struct {
    PatientNetworkID string `json:"patient_network_id" binding:"required"`
    AppointmentID    string `json:"appointment_id" binding:"omitempty,uuid"`
    TestName         string `json:"test_name" binding:"required,max=100"`
    Urgency          string `json:"urgency" binding:"required,oneof=routine urgent"`
    Notes            string `json:"notes" binding:"max=500"`
}

type ResultRequest struct {
    Summary  string         `json:"summary" binding:"required,max=1000"`
    Values   map[string]any `json:"values"`
    Abnormal bool           `json:"abnormal"`
}

type Order struct {
    ID          string         `json:"id"`
    PatientName string         `json:"patient_name"`
    NetworkID   string         `json:"network_id"`
    DoctorName  string         `json:"doctor_name"`
    Hospital    string         `json:"hospital"`
    TestName    string         `json:"test_name"`
    Urgency     string         `json:"urgency"`
    Notes       *string        `json:"notes"`
    Status      string         `json:"status"`
    Summary     *string        `json:"summary"`
    Values      map[string]any `json:"values"`
    Abnormal    *bool          `json:"abnormal"`
    CreatedAt   time.Time      `json:"created_at"`
    ResultedAt  *time.Time     `json:"resulted_at"`
}