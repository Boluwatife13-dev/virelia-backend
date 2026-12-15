package referrals

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"

	"virelia/internal/platform/httpx"
)

const create = `
	INSERT INTO referrals (
		patient_id, from_facility_id, from_doctor_id,
		to_facility_id, specialty, urgency,
		reason, question
	)
	SELECT
		p.id, $2, $3,
		f.id, $5, $6,
		$7, NULLIF($8, '')
	FROM patients p, facilities f
	WHERE p.network_id = $1
	AND f.id::text = $4
	AND f.status = 'approved'
	AND EXISTS (
		SELECT 1 FROM appointments a
		WHERE a.patient_id = p.id
		AND a.doctor_id = $3
		AND a.facility_id = $2
		AND a.status <> 'cancelled'
	)
	RETURNING id::text`

func (s *Service) Create(
	ctx context.Context,
	doctorID, facilityID string,
	req CreateRequest,
) (string, error) {
	if req.ToFacilityID == facilityID {
		return "", httpx.ErrReferSameHospital
	}

	networkID := strings.ToUpper(strings.TrimSpace(req.PatientNetworkID))

	var id string

	err := s.repo.db.QueryRow(ctx, create,
		networkID, facilityID, doctorID,
		req.ToFacilityID,
		strings.TrimSpace(req.Specialty),
		req.Urgency,
		strings.TrimSpace(req.Reason),
		strings.TrimSpace(req.Question),
	).Scan(&id)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", httpx.ErrReferralPatient
	}

	return id, err
}
