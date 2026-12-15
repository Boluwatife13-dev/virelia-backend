package prescriptions

import (
	"context"

	"github.com/jackc/pgx/v5"
)

const listQuery = `
	SELECT p.id, p.status,
	       st.first_name || ' ' || st.last_name,
	       f.name, p.notes, p.ends_on,
	       p.created_at, p.dispensed_at,
	       COALESCE((
	         SELECT json_agg(json_build_object(
	           'drug_name', i.drug_name,
	           'dose', i.dose,
	           'frequency', i.frequency,
	           'duration_days', i.duration_days,
	           'instructions', i.instructions
	         ))
	         FROM prescription_items i
	         WHERE i.prescription_id = p.id
	       ), '[]')
	FROM prescriptions p
	JOIN staff st ON st.user_id = p.doctor_id
	JOIN facilities f ON f.id = p.facility_id
	WHERE p.patient_id = $1
	ORDER BY p.created_at DESC
	LIMIT 100`

func (s *Service) list(
	ctx context.Context,
	patientID string,
) ([]Prescription, error) {
	rows, _ := s.db.Query(ctx, listQuery, patientID)

	return pgx.CollectRows(rows, pgx.RowToStructByPos[Prescription])
}

func (s *Service) ForPatient(
	ctx context.Context,
	d Doctor,
	networkID string,
) ([]Prescription, string, error) {
	patient, err := s.treated(ctx, d, networkID)
	if err != nil {
		return nil, "", err
	}

	list, err := s.list(ctx, patient)

	return list, patient, err
}

func (s *Service) Mine(
	ctx context.Context,
	userID string,
) ([]Prescription, error) {
	patient, err := s.patientID(ctx, "user_id", userID)
	if err != nil {
		return nil, err
	}

	return s.list(ctx, patient)
}
