ALTER TABLE facilities
  ADD COLUMN facility_code TEXT,
  ADD COLUMN director_name TEXT,
  ADD COLUMN director_phone TEXT,
  ADD COLUMN tracking_code TEXT UNIQUE;

CREATE TABLE facility_documents (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

  facility_id UUID NOT NULL
    REFERENCES facilities(id) ON DELETE CASCADE,

  kind TEXT NOT NULL CHECK (
    kind IN ('cac_certificate', 'state_licence')
  ),

  file_name TEXT NOT NULL,
  mime_type TEXT NOT NULL,
  size_bytes INT NOT NULL,
  content BYTEA NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

  UNIQUE (facility_id, kind)
);