CREATE TABLE lab_orders (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

  patient_id UUID NOT NULL REFERENCES patients(id),
  doctor_id UUID NOT NULL REFERENCES users(id),
  facility_id UUID NOT NULL REFERENCES facilities(id),
  appointment_id UUID REFERENCES appointments(id),

  test_name TEXT NOT NULL,
  urgency TEXT NOT NULL DEFAULT 'routine' CHECK (
    urgency IN ('routine', 'urgent')
  ),
  notes TEXT,

  status TEXT NOT NULL DEFAULT 'ordered' CHECK (
    status IN ('ordered', 'collected', 'resulted', 'cancelled')
  ),

  summary TEXT,
  result_values JSONB,
  abnormal BOOLEAN,
  handled_by UUID REFERENCES users(id),

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  collected_at TIMESTAMPTZ,
  resulted_at TIMESTAMPTZ
);

CREATE INDEX lab_orders_patient
  ON lab_orders (patient_id, created_at DESC);

CREATE INDEX lab_orders_queue
  ON lab_orders (facility_id, status);