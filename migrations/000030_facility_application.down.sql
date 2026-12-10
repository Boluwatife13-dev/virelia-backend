DROP TABLE IF EXISTS facility_documents;

ALTER TABLE facilities
  DROP COLUMN IF EXISTS facility_code,
  DROP COLUMN IF EXISTS director_name,
  DROP COLUMN IF EXISTS director_phone,
  DROP COLUMN IF EXISTS tracking_code;