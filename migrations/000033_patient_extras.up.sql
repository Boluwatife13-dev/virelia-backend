CREATE TABLE immunisations (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

  patient_id UUID NOT NULL
    REFERENCES patients(id) ON DELETE CASCADE,

  vaccine TEXT NOT NULL,
  dose_number INT NOT NULL CHECK (dose_number BETWEEN 1 AND 10),
  given_on DATE NOT NULL,
  batch_no TEXT,
  next_due DATE,

  recorded_by UUID NOT NULL REFERENCES users(id),
  facility_id UUID NOT NULL REFERENCES facilities(id),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX immunisations_patient
  ON immunisations (patient_id, given_on DESC);

CREATE TABLE visit_ratings (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

  appointment_id UUID NOT NULL UNIQUE
    REFERENCES appointments(id) ON DELETE CASCADE,

  patient_id UUID NOT NULL REFERENCES patients(id),
  doctor_id UUID NOT NULL REFERENCES users(id),
  facility_id UUID NOT NULL REFERENCES facilities(id),

  stars INT NOT NULL CHECK (stars BETWEEN 1 AND 5),
  comment TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX visit_ratings_facility
  ON visit_ratings (facility_id, doctor_id);

CREATE TABLE record_disputes (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

  entry_id UUID NOT NULL REFERENCES record_entries(id),
  patient_id UUID NOT NULL REFERENCES patients(id),
  facility_id UUID NOT NULL REFERENCES facilities(id),

  reason TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'open' CHECK (
    status IN ('open', 'resolved', 'rejected')
  ),

  response TEXT,
  handled_by UUID REFERENCES users(id),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  handled_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX record_disputes_one_open
  ON record_disputes (entry_id)
  WHERE status = 'open';

CREATE INDEX record_disputes_queue
  ON record_disputes (facility_id, status);