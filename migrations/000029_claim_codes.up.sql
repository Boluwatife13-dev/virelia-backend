CREATE TABLE claim_codes (
  patient_id UUID PRIMARY KEY
    REFERENCES patients(id) ON DELETE CASCADE,

  code_hash TEXT NOT NULL,
  attempts INT NOT NULL DEFAULT 0,
  issued_by UUID NOT NULL REFERENCES users(id),
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);