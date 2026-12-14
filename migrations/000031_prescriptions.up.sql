CREATE TABLE allergies (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

  patient_id UUID NOT NULL
    REFERENCES patients(id) ON DELETE CASCADE,

  substance TEXT NOT NULL,
  reaction TEXT,
  severity TEXT NOT NULL CHECK (
    severity IN ('mild', 'moderate', 'severe')
  ),

  recorded_by UUID NOT NULL REFERENCES users(id),
  facility_id UUID NOT NULL REFERENCES facilities(id),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX allergies_patient_substance
  ON allergies (patient_id, lower(substance));

CREATE TABLE prescriptions (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

  patient_id UUID NOT NULL REFERENCES patients(id),
  doctor_id UUID NOT NULL REFERENCES users(id),
  facility_id UUID NOT NULL REFERENCES facilities(id),
  appointment_id UUID REFERENCES appointments(id),

  status TEXT NOT NULL DEFAULT 'active' CHECK (
    status IN ('active', 'dispensed', 'cancelled')
  ),

  notes TEXT,
  allergy_override TEXT,
  cancel_reason TEXT,

  dispensed_by UUID REFERENCES users(id),
  dispensed_at TIMESTAMPTZ,

  ends_on DATE NOT NULL,
  last_reminded_on DATE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX prescriptions_patient
  ON prescriptions (patient_id, created_at DESC);

CREATE TABLE prescription_items (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

  prescription_id UUID NOT NULL
    REFERENCES prescriptions(id) ON DELETE CASCADE,

  drug_name TEXT NOT NULL,
  dose TEXT NOT NULL,
  frequency TEXT NOT NULL,
  duration_days INT NOT NULL CHECK (duration_days BETWEEN 1 AND 365),
  instructions TEXT
);