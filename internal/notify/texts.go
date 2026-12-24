package notify

import (
	"context"
	"html"
	"log"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Texts struct {
	DB   *pgxpool.Pool
	Mail Brevo
	SMS  Termii
}

func (t Texts) SendSMS(ctx context.Context, to, message string) error {
	if t.SMS.APIKey != "" {
		return t.SMS.SendSMS(ctx, to, message)
	}

	var email string
	err := t.DB.QueryRow(ctx, `
        SELECT email FROM users
        WHERE phone = $1 AND status = 'active'`, to,
	).Scan(&email)
	if err != nil {
		log.Printf("no email for %s, message skipped", to)
		return nil
	}

	text := html.EscapeString(strings.TrimPrefix(message, "Virelia: "))

	body := `<div style="font-family:Arial,sans-serif;max-width:520px;margin:auto;padding:24px">` +
		`<div style="background:#0f8a4b;color:#fff;padding:16px 20px;border-radius:12px 12px 0 0;font-size:18px;font-weight:bold">Virelia</div>` +
		`<div style="border:1px solid #e3ebe6;border-top:0;padding:20px;border-radius:0 0 12px 12px;color:#1d2b24;font-size:15px;line-height:1.6">` +
		`<p style="margin:0">` + text + `</p></div></div>`

	return t.Mail.Send(ctx, email, "A message from Virelia", body)
}
