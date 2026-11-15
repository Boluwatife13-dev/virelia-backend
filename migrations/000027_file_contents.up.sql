ALTER TABLE patient_files
ADD COLUMN facility_id UUID REFERENCES facilities(id);

CREATE TABLE file_contents (
  file_id UUID PRIMARY KEY
    REFERENCES patient_files(id) ON DELETE CASCADE,
  data BYTEA NOT NULL
);