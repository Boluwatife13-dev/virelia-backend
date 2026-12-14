CREATE TABLE doctor_time_off (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

  doctor_id UUID NOT NULL
    REFERENCES staff(user_id) ON DELETE CASCADE,

  starts_on DATE NOT NULL,
  ends_on DATE NOT NULL,
  reason TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

  CHECK (starts_on <= ends_on)
);

CREATE INDEX doctor_time_off_doctor
  ON doctor_time_off (doctor_id, ends_on);