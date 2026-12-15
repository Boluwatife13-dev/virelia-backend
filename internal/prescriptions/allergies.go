package prescriptions

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"virelia/internal/platform/httpx"
)

func (s *Service) AddAllergy(
	ctx context.Context,
	d Doctor,
	networkID string,
	req AllergyRequest,
) (string, error) {
	patient, err := s.treated(ctx, d, networkID)
	if err != nil {
		return "", err
	}

	var id string

	err = s.db.QueryRow(ctx, `
		INSERT INTO allergies (
		  patient_id, substance, reaction,
		  severity, recorded_by, facility_id
		)
		VALUES ($1, $2, NULLIF($3, ''), $4, $5, $6)
		RETURNING id`,
		patient, strings.TrimSpace(req.Substance),
		strings.TrimSpace(req.Reaction), req.Severity,
		d.ID, d.FacilityID,
	).Scan(&id)

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return "", httpx.ErrAllergyExists
	}

	return id, err
}

func (s *Service) allergies(
	ctx context.Context,
	patientID string,
) ([]Allergy, error) {
	rows, _ := s.db.Query(ctx, `
		SELECT id, substance, reaction, severity, created_at
		FROM allergies
		WHERE patient_id = $1
		ORDER BY substance`, patientID)

	return pgx.CollectRows(rows, pgx.RowToStructByPos[Allergy])
}

func (s *Service) AllergiesFor(
	ctx context.Context,
	d Doctor,
	networkID string,
) ([]Allergy, string, error) {
	patient, err := s.treated(ctx, d, networkID)
	if err != nil {
		return nil, "", err
	}

	list, err := s.allergies(ctx, patient)

	return list, patient, err
}

func (s *Service) MyAllergies(
	ctx context.Context,
	userID string,
) ([]Allergy, error) {
	patient, err := s.patientID(ctx, "user_id", userID)
	if err != nil {
		return nil, err
	}

	return s.allergies(ctx, patient)
}

func clashes(list []Allergy, items []Item) []string {
	var found []string

	for _, a := range list {
		allergen := strings.ToLower(a.Substance)

		for _, it := range items {
			drug := strings.ToLower(it.DrugName)

			if strings.Contains(drug, allergen) ||
				strings.Contains(allergen, drug) {
				found = append(found, a.Substance)
				break
			}
		}
	}

	return found
}
