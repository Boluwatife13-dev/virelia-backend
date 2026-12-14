package labs

import (
    "context"
    "errors"

    "github.com/jackc/pgx/v5"
)

const listQuery = `
    SELECT l.id,
           p.first_name || ' ' || p.last_name,
           p.network_id,
           st.first_name || ' ' || st.last_name,
           f.name, l.test_name, l.urgency, l.notes,
           l.status, l.summary, l.result_values,
           l.abnormal, l.created_at, l.resulted_at
    FROM lab_orders l
    JOIN patients p ON p.id = l.patient_id
    JOIN staff st ON st.user_id = l.doctor_id
    JOIN facilities f ON f.id = l.facility_id
    `

func notFound(err error) error {
    if errors.Is(err, pgx.ErrNoRows) {
        return ErrNotFound
    }

    return err
}

func (s *Service) list(
    ctx context.Context,
    where string,
    args ...any,
) ([]Order, error) {
    rows, _ := s.db.Query(ctx,
        listQuery+where+" ORDER BY l.created_at DESC LIMIT 100",
        args...)

    return pgx.CollectRows(rows, pgx.RowToStructByPos[Order])
}

func (s *Service) ForPatient(
    ctx context.Context,
    d Staff,
    networkID string,
) ([]Order, string, error) {
    patient, err := s.treated(ctx, d, networkID)
    if err != nil {
        return nil, "", err
    }

    list, err := s.list(ctx, "WHERE l.patient_id = $1", patient)

    return list, patient, err
}

func (s *Service) Queue(
    ctx context.Context,
    st Staff,
    status string,
) ([]Order, error) {
    if status == "" {
        status = "ordered"
    }

    return s.list(ctx,
        "WHERE l.facility_id = $1 AND l.status = $2",
        st.FacilityID, status)
}

func (s *Service) Mine(
    ctx context.Context,
    userID string,
) ([]Order, error) {
    patient, err := s.patientID(ctx, "user_id", userID)
    if err != nil {
        return nil, err
    }

    return s.list(ctx,
        "WHERE l.patient_id = $1 AND l.status <> 'cancelled'",
        patient)
}