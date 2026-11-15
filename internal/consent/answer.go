package consent

import "context"

type Answer struct {
	AppConsent
	Decision string
	Method   string
	Witness  string
	FormRef  string
	Share    bool
}

const save = `
	INSERT INTO consents (
		patient_id, subject, subject_id,
		from_facility_id, to_facility_id,
		decision, share_records, method, given_by,
		witness_name, form_reference
	)
	VALUES (
		$1, $2, $3, $4, $5,
		$6, $6 = 'granted' AND $11, $7, $8,
		NULLIF($9, ''), NULLIF($10, '')
	)`

func Save(ctx context.Context, db DB, a Answer) error {
	_, err := db.Exec(ctx, save,
		a.PatientID, a.Subject, a.SubjectID,
		a.FromFacilityID, a.ToFacilityID,
		a.Decision, a.Method, a.GivenBy,
		a.Witness, a.FormRef, a.Share,
	)

	return err
}

const withdraw = `
	UPDATE consents
	SET withdrawn_at = now(), withdrawn_by = $3
	WHERE subject = $1
	AND subject_id = $2
	AND withdrawn_at IS NULL`

func Withdraw(
	ctx context.Context,
	db DB,
	subject, subjectID, by string,
) error {
	_, err := db.Exec(ctx, withdraw, subject, subjectID, by)

	return err
}
