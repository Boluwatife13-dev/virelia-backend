package referrals

const (
	byPatient = "p.user_id = $2"
	byDesk    = "r.from_facility_id = $2"
)

const waiting = `
	SELECT
		r.patient_id,
		r.from_facility_id,
		r.to_facility_id
	FROM referrals r
	JOIN patients p ON p.id = r.patient_id
	WHERE r.id::text = $1
	AND r.status = 'awaiting_consent'
	AND `

const decide = `
	UPDATE referrals
	SET
		status = CASE
			WHEN $2 = 'granted' THEN 'awaiting_sender'
			ELSE 'refused'
		END,
		share_records = ($2 = 'granted' AND $3),
		updated_at = now()
	WHERE id = $1`
