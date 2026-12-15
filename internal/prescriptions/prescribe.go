package prescriptions

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"virelia/internal/platform/httpx"
)

func longest(items []Item) int {
	days := 1

	for _, it := range items {
		days = max(days, it.DurationDays)
	}

	return days
}

func (s *Service) Prescribe(
	ctx context.Context,
	d Doctor,
	req PrescribeRequest,
) (string, error) {
	patient, err := s.treated(ctx, d, req.PatientNetworkID)
	if err != nil {
		return "", err
	}

	list, err := s.allergies(ctx, patient)
	if err != nil {
		return "", err
	}

	override := strings.TrimSpace(req.AllergyOverride)
	matches := clashes(list, req.Items)

	if len(matches) > 0 && override == "" {
		return "", &httpx.AllergyError{Matches: matches}
	}

	endsOn := time.Now().AddDate(0, 0, longest(req.Items))

	var id string

	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			INSERT INTO prescriptions (
			  patient_id, doctor_id, facility_id,
			  appointment_id, notes, allergy_override, ends_on
			)
			VALUES (
			  $1, $2, $3, NULLIF($4, '')::uuid,
			  NULLIF($5, ''), NULLIF($6, ''), $7
			)
			RETURNING id`,
			patient, d.ID, d.FacilityID, req.AppointmentID,
			strings.TrimSpace(req.Notes), override, endsOn,
		).Scan(&id)
		if err != nil {
			return err
		}

		for _, it := range req.Items {
			_, err := tx.Exec(ctx, `
				INSERT INTO prescription_items (
				  prescription_id, drug_name, dose,
				  frequency, duration_days, instructions
				)
				VALUES ($1, $2, $3, $4, $5, $6)`,
				id, strings.TrimSpace(it.DrugName), it.Dose,
				it.Frequency, it.DurationDays, it.Instructions,
			)
			if err != nil {
				return err
			}
		}

		return nil
	})

	return id, err
}
