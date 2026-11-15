package consent

import "context"

const grant = `
	INSERT INTO consents (
		patient_id, subject, subject_id,
		from_facility_id, to_facility_id,
		decision, share_records, method, given_by
	)
	VALUES ($1, $2, $3, $4, $5, 'granted', true, 'app', $6)`

func Grant(ctx context.Context, db DB, c AppConsent) error {
	_, err := db.Exec(ctx, grant,
		c.PatientID, c.Subject, c.SubjectID,
		c.FromFacilityID, c.ToFacilityID, c.GivenBy,
	)

	return err
}

const active = `
	SELECT EXISTS (
		SELECT 1 FROM consents
		WHERE subject = $1
		AND subject_id = $2
		AND decision = 'granted'
		AND withdrawn_at IS NULL
	)`

func Active(
	ctx context.Context,
	db DB,
	subject, subjectID string,
) (bool, error) {
	var ok bool

	err := db.QueryRow(ctx, active, subject, subjectID).Scan(&ok)

	return ok, err
}
