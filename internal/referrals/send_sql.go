package referrals

const toSend = `
	SELECT
		p.network_id,
		r.urgency,
		r.share_records,
		r.patient_id
	FROM referrals r
	JOIN patients p ON p.id = r.patient_id
	WHERE r.id::text = $1
	AND r.from_facility_id = $2
	AND r.status = 'awaiting_sender'
	AND EXISTS (
		SELECT 1 FROM consents c
		WHERE c.subject = 'referral'
		AND c.subject_id = r.id
		AND c.decision = 'granted'
		AND c.withdrawn_at IS NULL
	)
	FOR UPDATE OF r`

const markSent = `
	UPDATE referrals
	SET
		status = 'sent',
		sender_id = $2,
		sent_at = now(),
		respond_by = $3,
		updated_at = now()
	WHERE id = $1`

const copyEntries = `
	INSERT INTO referral_records (referral_id, entry_id)
	SELECT $1::uuid, e.id
	FROM record_entries e
	WHERE e.patient_id = $2
	AND e.facility_id = $3
	AND NOT EXISTS (
		SELECT 1 FROM record_entries c
		WHERE c.replaces_id = e.id
	)`
