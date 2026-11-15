package referrals

const toAccept = `
	SELECT patient_id
	FROM referrals
	WHERE id::text = $1
	AND to_facility_id = $2
	AND status = 'sent'`

const markAccepted = `
	UPDATE referrals
	SET
		status = 'accepted',
		appointment_id = $3,
		decided_by = $2,
		decided_at = now(),
		updated_at = now()
	WHERE id = $1
	AND status = 'sent'`

const attach = `
	INSERT INTO consultation_records
		(appointment_id, entry_id, attached_by)
	SELECT $1::uuid, entry_id, $3
	FROM referral_records
	WHERE referral_id = $2::uuid
	ON CONFLICT DO NOTHING`

const markDeclined = `
	UPDATE referrals
	SET
		status = 'declined',
		decline_reason = $4,
		decided_by = $3,
		decided_at = now(),
		updated_at = now()
	WHERE id::text = $1
	AND to_facility_id = $2
	AND status = 'sent'`
