package transfers

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
)

var (
	ErrSameHospital = errors.New("you cannot request records from your own hospital")
	ErrNoRecords    = errors.New("no records for this patient at that hospital, or the appointment is not at your hospital")
)

type AskRequest struct {
	PatientNetworkID  string `json:"patient_network_id" binding:"required"`
	HoldingFacilityID string `json:"holding_facility_id" binding:"required,uuid"`
	Reason            string `json:"reason" binding:"required,max=300"`
	AppointmentID     string `json:"appointment_id" binding:"omitempty,uuid"`
}

const ask = `
	INSERT INTO transfers (
		patient_id, requesting_facility_id,
		holding_facility_id, requested_by,
		reason, appointment_id
	)
	SELECT p.id, $2, $3, $4, $5, NULLIF($6, '')::uuid
	FROM patients p
	WHERE p.network_id = $1
	AND EXISTS (
		SELECT 1 FROM record_entries e
		WHERE e.patient_id = p.id
		AND e.facility_id = $3
	)
	AND (
		$6 = '' OR EXISTS (
			SELECT 1 FROM appointments a
			WHERE a.id = NULLIF($6, '')::uuid
			AND a.patient_id = p.id
			AND a.facility_id = $2
		)
	)
	RETURNING id::text`

func (s *Service) Ask(
	ctx context.Context,
	facilityID, adminID string,
	req AskRequest,
) (string, error) {
	if req.HoldingFacilityID == facilityID {
		return "", ErrSameHospital
	}

	networkID := strings.ToUpper(strings.TrimSpace(req.PatientNetworkID))

	var id string

	err := s.repo.db.QueryRow(ctx, ask,
		networkID, facilityID, req.HoldingFacilityID,
		adminID, strings.TrimSpace(req.Reason), req.AppointmentID,
	).Scan(&id)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNoRecords
	}

	return id, err
}
