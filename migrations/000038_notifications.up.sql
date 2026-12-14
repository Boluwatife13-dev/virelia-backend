CREATE TABLE notifications (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

  user_id UUID NOT NULL
    REFERENCES users(id) ON DELETE CASCADE,

  kind TEXT NOT NULL,
  title TEXT NOT NULL,
  body TEXT NOT NULL,
  link TEXT,
  read_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX notifications_user
  ON notifications (user_id, created_at DESC);

CREATE FUNCTION notify_user(
  uid UUID, kind TEXT, title TEXT, body TEXT, link TEXT
) RETURNS void AS $$
BEGIN
  IF uid IS NOT NULL THEN
    INSERT INTO notifications (user_id, kind, title, body, link)
    VALUES (uid, kind, title, body, link);
  END IF;
END;
$$ LANGUAGE plpgsql;

CREATE FUNCTION patient_user(pid UUID) RETURNS UUID AS $$
  SELECT user_id FROM patients WHERE id = pid;
$$ LANGUAGE sql STABLE;

CREATE FUNCTION wat_time(t TIMESTAMPTZ) RETURNS TEXT AS $$
  SELECT to_char(t AT TIME ZONE 'Africa/Lagos', 'Dy DD Mon, HH24:MI');
$$ LANGUAGE sql STABLE;

CREATE FUNCTION on_appointment() RETURNS trigger AS $$
BEGIN
  IF TG_OP = 'INSERT' THEN
    PERFORM notify_user(
      patient_user(NEW.patient_id), 'appointment',
      'Appointment booked',
      'Your appointment on ' || wat_time(NEW.starts_at) || ' is booked.',
      'appointments');
    PERFORM notify_user(
      NEW.doctor_id, 'appointment',
      'New appointment',
      'A patient booked you for ' || wat_time(NEW.starts_at) || '.',
      'appointments');
  ELSIF NEW.status = 'cancelled' AND OLD.status <> 'cancelled' THEN
    PERFORM notify_user(
      patient_user(NEW.patient_id), 'appointment',
      'Appointment cancelled',
      'Your appointment on ' || wat_time(NEW.starts_at) || ' was cancelled.',
      'appointments');
    PERFORM notify_user(
      NEW.doctor_id, 'appointment',
      'Appointment cancelled',
      'The appointment on ' || wat_time(NEW.starts_at) || ' was cancelled.',
      'appointments');
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER appointments_notify
  AFTER INSERT OR UPDATE OF status ON appointments
  FOR EACH ROW EXECUTE FUNCTION on_appointment();

CREATE FUNCTION on_prescription() RETURNS trigger AS $$
BEGIN
  PERFORM notify_user(
    patient_user(NEW.patient_id), 'prescription',
    'New prescription',
    'Your doctor has sent you a new prescription.',
    'prescriptions');
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER prescriptions_notify
  AFTER INSERT ON prescriptions
  FOR EACH ROW EXECUTE FUNCTION on_prescription();

CREATE FUNCTION on_lab_result() RETURNS trigger AS $$
BEGIN
  IF NEW.status = 'resulted' AND OLD.status <> 'resulted' THEN
    PERFORM notify_user(
      patient_user(NEW.patient_id), 'lab',
      'Lab result ready',
      'Your ' || NEW.test_name || ' result is ready.',
      'labs');
    PERFORM notify_user(
      NEW.doctor_id, 'lab',
      'Lab result ready',
      'A ' || NEW.test_name || ' result you ordered is ready.',
      'labs');
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER lab_orders_notify
  AFTER UPDATE OF status ON lab_orders
  FOR EACH ROW EXECUTE FUNCTION on_lab_result();

CREATE FUNCTION on_consult_message() RETURNS trigger AS $$
DECLARE
  doc UUID;
  pat UUID;
BEGIN
  SELECT a.doctor_id, patient_user(a.patient_id)
  INTO doc, pat
  FROM appointments a
  WHERE a.id = NEW.appointment_id;

  PERFORM notify_user(
    CASE WHEN NEW.sender_id = doc THEN pat ELSE doc END,
    'message', 'New message',
    left(NEW.body, 80),
    'consult/' || NEW.appointment_id);
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER consult_messages_notify
  AFTER INSERT ON consult_messages
  FOR EACH ROW EXECUTE FUNCTION on_consult_message();

CREATE FUNCTION on_dispute() RETURNS trigger AS $$
BEGIN
  IF NEW.status <> 'open' AND OLD.status = 'open' THEN
    PERFORM notify_user(
      patient_user(NEW.patient_id), 'dispute',
      'Dispute ' || NEW.status,
      COALESCE(NEW.response, 'The hospital has replied.'),
      'disputes');
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER record_disputes_notify
  AFTER UPDATE OF status ON record_disputes
  FOR EACH ROW EXECUTE FUNCTION on_dispute();