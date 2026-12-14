package care

import (
    "context"
    "errors"
    "strings"

    "github.com/jackc/pgx/v5"
)

const disputeQuery = `
    SELECT d.id, d.entry_id, e.kind,
           p.first_name || ' ' || p.last_name,
           p.network_id, d.reason, d.status,
           d.response, d.created_at, d.handled_at
    FROM record_disputes d
    JOIN record_entries e ON e.id = d.entry_id
    JOIN patients p ON p.id = d.patient_id
    `

func (s *Service) Dispute(
    ctx context.Context,
    userID, entryID string,
    req DisputeRequest,
) (string, error) {
    patient, err := s.patientID(ctx, "user_id", userID)
    if err != nil {
        return "", err
    }

    var id string

    err = s.db.QueryRow(ctx, `
        INSERT INTO record_disputes (
          entry_id, patient_id, facility_id, reason
        )
        SELECT e.id, e.patient_id, e.facility_id, $3
        FROM record_entries e
        WHERE e.id::text = $1
        AND e.patient_id = $2
        RETURNING id`,
        entryID, patient, strings.TrimSpace(req.Reason),
    ).Scan(&id)

    switch {
    case errors.Is(err, pgx.ErrNoRows):
        return "", ErrNoEntry
    case duplicate(err):
        return "", ErrOpenDispute
    }

    return id, err
}

func (s *Service) disputes(
    ctx context.Context,
    where string,
    args ...any,
) ([]Dispute, error) {
    rows, _ := s.db.Query(ctx,
        disputeQuery+where+" ORDER BY d.created_at DESC LIMIT 100",
        args...)

    return pgx.CollectRows(rows, pgx.RowToStructByPos[Dispute])
}

func (s *Service) MyDisputes(
    ctx context.Context,
    userID string,
) ([]Dispute, error) {
    patient, err := s.patientID(ctx, "user_id", userID)
    if err != nil {
        return nil, err
    }

    return s.disputes(ctx, "WHERE d.patient_id = $1", patient)
}

func (s *Service) FacilityDisputes(
    ctx context.Context,
    facilityID, status string,
) ([]Dispute, error) {
    if status == "" {
        status = "open"
    }

    return s.disputes(ctx,
        "WHERE d.facility_id = $1 AND d.status = $2",
        facilityID, status)
}

func (s *Service) Handle(
    ctx context.Context,
    st Staff,
    id string,
    req HandleRequest,
) error {
    tag, err := s.db.Exec(ctx, `
        UPDATE record_disputes
        SET status = $3,
            response = $4,
            handled_by = $5,
            handled_at = now()
        WHERE id::text = $1
        AND facility_id = $2
        AND status = 'open'`,
        id, st.FacilityID, req.Status,
        strings.TrimSpace(req.Response), st.ID)

    if err == nil && tag.RowsAffected() == 0 {
        return ErrNotFound
    }

    return err
}