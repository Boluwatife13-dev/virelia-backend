package consult

import (
    "context"
    "errors"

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

func (s *Service) visit(
    ctx context.Context,
    appointmentID, userID string,
) (Visit, error) {
    var v Visit

    err := s.db.QueryRow(ctx, `
        SELECT a.doctor_id = $2,
               COALESCE(p.user_id = $2, false),
               a.status, a.meeting_url,
               COALESCE(u.phone, p.phone)
        FROM appointments a
        JOIN patients p ON p.id = a.patient_id
        LEFT JOIN users u ON u.id = p.user_id
        WHERE a.id::text = $1`,
        appointmentID, userID,
    ).Scan(&v.IsDoctor, &v.IsPatient, &v.Status, &v.MeetingURL, &v.Phone)

    if errors.Is(err, pgx.ErrNoRows) {
        return v, ErrNotFound
    }

    if err == nil && !v.IsDoctor && !v.IsPatient {
        return v, ErrNotFound
    }

    return v, err
}

func open(v Visit) bool {
    switch v.Status {
    case "booked", "checked_in", "completed":
        return true
    }

    return false
}