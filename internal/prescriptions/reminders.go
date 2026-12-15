package prescriptions

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SMS interface {
	SendSMS(ctx context.Context, to, message string) error
}

var wat = time.FixedZone("WAT", 3600)

const dueToday = `
	UPDATE prescriptions p
	SET last_reminded_on = current_date
	FROM patients pt
	LEFT JOIN users u ON u.id = pt.user_id
	WHERE pt.id = p.patient_id
	AND p.status IN ('active', 'dispensed')
	AND p.ends_on >= current_date
	AND (p.last_reminded_on IS NULL
	     OR p.last_reminded_on < current_date)
	RETURNING COALESCE(u.phone, pt.phone), (
	  SELECT string_agg(i.drug_name, ', ')
	  FROM prescription_items i
	  WHERE i.prescription_id = p.id
	)`

type due struct {
	Phone *string
	Drugs *string
}

func StartReminders(
	ctx context.Context,
	db *pgxpool.Pool,
	sms SMS,
) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()

	for {
		if time.Now().In(wat).Hour() >= 8 {
			remind(ctx, db, sms)
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func remind(ctx context.Context, db *pgxpool.Pool, sms SMS) {
	rows, _ := db.Query(ctx, dueToday)

	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[due])
	if err != nil {
		log.Printf("medicine reminders: %v", err)
		return
	}

	for _, d := range list {
		if d.Phone == nil || d.Drugs == nil {
			continue
		}

		text := "Virelia reminder: remember to take your " +
			"medicine today: " + *d.Drugs + "."

		err := sms.SendSMS(ctx, *d.Phone, text)
		if err != nil {
			log.Printf("medicine reminder failed: %v", err)
		}
	}
}
