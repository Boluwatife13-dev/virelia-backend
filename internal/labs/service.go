package labs

import (
    "context"
    "errors"
    "strings"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

type SMS interface {
    SendSMS(ctx context.Context, to, message string) error
}

type Service struct {
    db  *pgxpool.Pool
    sms SMS
}

func NewService(db *pgxpool.Pool, sms SMS) *Service {
    return &Service{db, sms}
}

func (s *Service) patientID(
    ctx context.Context,
    column, value string,
) (string, error) {
    var id string

    err := s.db.QueryRow(ctx,
        `SELECT id FROM patients WHERE `+column+` = $1`, value,
    ).Scan(&id)

    if errors.Is(err, pgx.ErrNoRows) {
        return "", ErrNoPatient
    }

    return id, err
}

func (s *Service) treated(
    ctx context.Context,
    d Staff,
    networkID string,
) (string, error) {
    networkID = strings.ToUpper(strings.TrimSpace(networkID))

    patient, err := s.patientID(ctx, "network_id", networkID)
    if err != nil {
        return "", err
    }

    var ok bool

    err = s.db.QueryRow(ctx, `
        SELECT EXISTS (
            SELECT 1 FROM appointments
            WHERE doctor_id = $1
            AND facility_id = $2
            AND patient_id = $3
            AND status <> 'cancelled'
        )`, d.ID, d.FacilityID, patient,
    ).Scan(&ok)

    if err == nil && !ok {
        return "", ErrNotTreating
    }

    return patient, err
}

func (s *Service) change(
    ctx context.Context,
    query string,
    args ...any,
) error {
    tag, err := s.db.Exec(ctx, query, args...)

    if err == nil && tag.RowsAffected() == 0 {
        return ErrNotFound
    }

    return err
}