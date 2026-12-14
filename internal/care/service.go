package care

import (
    "context"
    "errors"
    "strings"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
    db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
    return &Service{db}
}

func duplicate(err error) bool {
    var pgErr *pgconn.PgError

    return errors.As(err, &pgErr) && pgErr.Code == "23505"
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