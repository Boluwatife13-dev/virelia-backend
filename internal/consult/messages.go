package consult

import (
    "context"
    "strings"

    "github.com/jackc/pgx/v5"
)

func (s *Service) Send(
    ctx context.Context,
    appointmentID, userID string,
    req MessageRequest,
) (string, error) {
    v, err := s.visit(ctx, appointmentID, userID)
    if err != nil {
        return "", err
    }

    if !open(v) {
        return "", ErrClosed
    }

    var id string

    err = s.db.QueryRow(ctx, `
        INSERT INTO consult_messages (
          appointment_id, sender_id, body
        )
        VALUES ($1::uuid, $2, $3)
        RETURNING id`,
        appointmentID, userID, strings.TrimSpace(req.Body),
    ).Scan(&id)

    return id, err
}

func (s *Service) Thread(
    ctx context.Context,
    appointmentID, userID, after string,
) ([]Message, error) {
    _, err := s.visit(ctx, appointmentID, userID)
    if err != nil {
        return nil, err
    }

    _, err = s.db.Exec(ctx, `
        UPDATE consult_messages
        SET read_at = now()
        WHERE appointment_id::text = $1
        AND sender_id <> $2
        AND read_at IS NULL`,
        appointmentID, userID)
    if err != nil {
        return nil, err
    }

    rows, _ := s.db.Query(ctx, `
        SELECT m.id,
               CASE WHEN m.sender_id = a.doctor_id
                    THEN 'doctor' ELSE 'patient' END,
               m.body, m.created_at, m.read_at
        FROM consult_messages m
        JOIN appointments a ON a.id = m.appointment_id
        WHERE m.appointment_id::text = $1
        AND m.created_at > COALESCE(
          NULLIF($2, '')::timestamptz, '-infinity'
        )
        ORDER BY m.created_at
        LIMIT 200`,
        appointmentID, after)

    return pgx.CollectRows(rows, pgx.RowToStructByPos[Message])
}

func (s *Service) Unread(
    ctx context.Context,
    userID string,
) (int64, error) {
    var n int64

    err := s.db.QueryRow(ctx, `
        SELECT COUNT(*)
        FROM consult_messages m
        JOIN appointments a ON a.id = m.appointment_id
        JOIN patients p ON p.id = a.patient_id
        WHERE m.read_at IS NULL
        AND m.sender_id <> $1
        AND (a.doctor_id = $1 OR p.user_id = $1)`,
        userID,
    ).Scan(&n)

    return n, err
}