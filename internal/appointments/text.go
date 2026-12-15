package appointments

import (
	"context"
	"log"
	"time"
)

type SMS interface {
	SendSMS(ctx context.Context, to, message string) error
}

func (s *Service) textBooking(appointmentID string) {
	ctx, cancel := context.WithTimeout(
		context.Background(), 30*time.Second,
	)
	defer cancel()

	var phone *string
	var doctor, hospital string
	var startsAt time.Time

	err := s.repo.db.QueryRow(ctx, `
		SELECT COALESCE(u.phone, p.phone),
		       st.last_name, f.name, a.starts_at
		FROM appointments a
		JOIN patients p ON p.id = a.patient_id
		LEFT JOIN users u ON u.id = p.user_id
		JOIN staff st ON st.user_id = a.doctor_id
		JOIN facilities f ON f.id = a.facility_id
		WHERE a.id = $1`, appointmentID,
	).Scan(&phone, &doctor, &hospital, &startsAt)

	if err != nil || phone == nil {
		return
	}

	when := startsAt.In(wat).Format("Mon 2 Jan, 3:04 PM")

	message := "Virelia: your appointment with Dr " + doctor +
		" at " + hospital + " is on " + when + "."

	err = s.sms.SendSMS(ctx, *phone, message)
	if err != nil {
		log.Printf("sms for appointment %s failed: %v",
			appointmentID, err)
	}
}
