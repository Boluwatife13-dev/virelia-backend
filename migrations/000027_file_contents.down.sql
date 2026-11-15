DROP TABLE IF EXISTS file_contents;

ALTER TABLE patient_files
DROP COLUMN IF EXISTS facility_id;