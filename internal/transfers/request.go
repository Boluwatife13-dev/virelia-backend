package transfers

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"virelia/internal/consent"

	"virelia/internal/platform/httpx"
)

const myAppointment = `
	SELECT a.patient_id, a.facility_id
	FROM appointments a
	JOIN patients p ON p.id = a.patient_id
	WHERE a.id::text = $1
	AND p.user_id = $2`

const otherHolders = `
	SELECT DISTINCT facility_id::text
	FROM record_entries
	WHERE patient_id = $1
	AND facility_id <> $2`

const insertTransfer = `
	INSERT INTO transfers (
		patient_id, requesting_facility_id,
		holding_facility_id, requested_by, reason,
		status, respond_by, appointment_id
	)
	VALUES (
		$1, $2, $3, $4, 'Patient booked an appointment',
		'awaiting_holder', now() + interval '24 hours', $5
	)
	RETURNING id::text`

func (s *Service) ForBooking(
	ctx context.Context,
	userID, appointmentID string,
) (int, error) {
	count := 0

	err := pgx.BeginFunc(ctx, s.repo.db, func(tx pgx.Tx) error {
		var patient, here string

		err := tx.QueryRow(ctx, myAppointment, appointmentID, userID).
			Scan(&patient, &here)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.ErrTransferNotFound
		}
		if err != nil {
			return err
		}

		rows, _ := tx.Query(ctx, otherHolders, patient, here)

		list, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}

		for _, holder := range list {
			err := request(ctx, tx, patient, here, holder,
				userID, appointmentID)
			if err != nil {
				return err
			}
		}

		count = len(list)

		return nil
	})

	return count, err
}

func request(
	ctx context.Context,
	tx pgx.Tx,
	patient, to, from, userID, appointmentID string,
) error {
	var id string

	err := tx.QueryRow(ctx, insertTransfer,
		patient, to, from, userID, appointmentID,
	).Scan(&id)
	if err != nil {
		return err
	}

	return consent.Grant(ctx, tx, consent.AppConsent{
		PatientID:      patient,
		Subject:        "transfer",
		SubjectID:      id,
		FromFacilityID: from,
		ToFacilityID:   to,
		GivenBy:        userID,
	})
}
