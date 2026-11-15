ALTER TABLE transfers
ADD COLUMN appointment_id UUID REFERENCES appointments(id);

CREATE INDEX ON transfers (appointment_id);