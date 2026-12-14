package care

import (
    "context"
    "strings"

    "github.com/jackc/pgx/v5"
)

func (s *Service) AddImmunisation(
    ctx context.Context,
    d Staff,
    networkID string,
    req ImmunisationRequest,
) (string, error) {
    patient, err := s.treated(ctx, d, networkID)
    if err != nil {
        return "", err
    }

    var id string

    err = s.db.QueryRow(ctx, `
        INSERT INTO immunisations (
          patient_id, vaccine, dose_number, given_on,
          batch_no, next_due, recorded_by, facility_id
        )
        VALUES (
          $1, $2, $3, $4::date, NULLIF($5, ''),
          NULLIF($6, '')::date, $7, $8
        )
        RETURNING id`,
        patient, strings.TrimSpace(req.Vaccine), req.Dose,
        req.GivenOn, strings.TrimSpace(req.BatchNo),
        req.NextDue, d.ID, d.FacilityID,
    ).Scan(&id)

    return id, err
}

func (s *Service) immunisations(
    ctx context.Context,
    patientID string,
) ([]Immunisation, error) {
    rows, _ := s.db.Query(ctx, `
        SELECT i.id, i.vaccine, i.dose_number, i.given_on,
               i.batch_no, i.next_due, f.name, i.created_at
        FROM immunisations i
        JOIN facilities f ON f.id = i.facility_id
        WHERE i.patient_id = $1
        ORDER BY i.given_on DESC`, patientID)

    return pgx.CollectRows(rows, pgx.RowToStructByPos[Immunisation])
}

func (s *Service) ImmunisationsFor(
    ctx context.Context,
    d Staff,
    networkID string,
) ([]Immunisation, string, error) {
    patient, err := s.treated(ctx, d, networkID)
    if err != nil {
        return nil, "", err
    }

    list, err := s.immunisations(ctx, patient)

    return list, patient, err
}

func (s *Service) MyImmunisations(
    ctx context.Context,
    userID string,
) ([]Immunisation, error) {
    patient, err := s.patientID(ctx, "user_id", userID)
    if err != nil {
        return nil, err
    }

    return s.immunisations(ctx, patient)
}