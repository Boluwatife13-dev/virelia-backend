package referrals

const mineToWithdraw = `
	SELECT r.appointment_id::text
	FROM referrals r
	JOIN patients p ON p.id = r.patient_id
	WHERE r.id::text = $1
	AND p.user_id = $2
	AND r.status IN ('awaiting_sender', 'sent', 'accepted')
	FOR UPDATE OF r`

const cancel = `
	UPDATE referrals
	SET status = 'cancelled', updated_at = now()
	WHERE id = $1`

const detach = `
	DELETE FROM consultation_records
	WHERE appointment_id = $1::uuid
	AND entry_id IN (
		SELECT entry_id FROM referral_records
		WHERE referral_id = $2::uuid
	)`

const doctorCancel = `
	UPDATE referrals
	SET status = 'cancelled', updated_at = now()
	WHERE id::text = $1
	AND from_doctor_id = $2
	AND status IN ('awaiting_consent', 'awaiting_sender')`
