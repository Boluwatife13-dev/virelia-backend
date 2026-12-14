DROP TRIGGER IF EXISTS record_disputes_notify ON record_disputes;
DROP TRIGGER IF EXISTS consult_messages_notify ON consult_messages;
DROP TRIGGER IF EXISTS lab_orders_notify ON lab_orders;
DROP TRIGGER IF EXISTS prescriptions_notify ON prescriptions;
DROP TRIGGER IF EXISTS appointments_notify ON appointments;

DROP FUNCTION IF EXISTS on_dispute();
DROP FUNCTION IF EXISTS on_consult_message();
DROP FUNCTION IF EXISTS on_lab_result();
DROP FUNCTION IF EXISTS on_prescription();
DROP FUNCTION IF EXISTS on_appointment();
DROP FUNCTION IF EXISTS wat_time(TIMESTAMPTZ);
DROP FUNCTION IF EXISTS patient_user(UUID);
DROP FUNCTION IF EXISTS notify_user(UUID, TEXT, TEXT, TEXT, TEXT);

DROP TABLE IF EXISTS notifications;