CREATE TABLE consult_messages (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

  appointment_id UUID NOT NULL
    REFERENCES appointments(id) ON DELETE CASCADE,

  sender_id UUID NOT NULL REFERENCES users(id),
  body TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  read_at TIMESTAMPTZ
);

CREATE INDEX consult_messages_thread
  ON consult_messages (appointment_id, created_at);

ALTER TABLE appointments
  ADD COLUMN meeting_url TEXT;