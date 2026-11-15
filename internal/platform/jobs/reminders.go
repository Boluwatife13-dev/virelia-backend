package jobs

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"virelia/internal/notify"
)

// Each query marks overdue items as reminded and
// returns them in one step, so a reminder is only
// ever sent once.
const overdueTransfers = `
    UPDATE transfers
    SET reminded_at = now()
    WHERE status = 'awaiting_holder'
    AND respond_by < now()
    AND reminded_at IS NULL
    RETURNING id::text, holding_facility_id::text`

const overdueReferrals = `
    UPDATE referrals
    SET reminded_at = now()
    WHERE status = 'sent'
    AND respond_by < now()
    AND reminded_at IS NULL
    RETURNING id::text, to_facility_id::text`

const adminEmails = `
    SELECT u.email
    FROM staff s
    JOIN users u ON u.id = s.user_id
    WHERE s.facility_id::text = $1
    AND s.role = 'hospital_admin'
    AND s.status = 'active'`

// overdue is one late item and the hospital
// that needs to act on it.
type overdue struct {
	ID         string
	FacilityID string
}

// The emails the admins receive.
const (
	transferSubject = "A records transfer is overdue"
	transferText    = "A patient's records transfer is waiting " +
		"for your hospital to send. Reference: "

	referralSubject = "A referral is overdue"
	referralText    = "A referred patient is waiting for your " +
		"hospital to accept or decline. Reference: "
)

func remind(
	ctx context.Context,
	db *pgxpool.Pool,
	mailer notify.Brevo,
) {
	nudge(ctx, db, mailer,
		overdueTransfers, transferSubject, transferText)

	nudge(ctx, db, mailer,
		overdueReferrals, referralSubject, referralText)
}

// nudge finds late items and emails each hospital's
// admins. Problems are logged, never fatal.
func nudge(
	ctx context.Context,
	db *pgxpool.Pool,
	mailer notify.Brevo,
	query, subject, text string,
) {
	rows, _ := db.Query(ctx, query)

	late, err := pgx.CollectRows(rows, pgx.RowToStructByPos[overdue])
	if err != nil {
		log.Printf("reminders: %v", err)
		return
	}

	for _, item := range late {
		rows, _ := db.Query(ctx, adminEmails, item.FacilityID)

		to, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			log.Printf("reminders: %v", err)
			continue
		}

		html := "<p>" + text + item.ID + "</p>"

		mailer.SendAll(ctx, to, subject, html)
	}
}
