ALTER TABLE facilities ADD CONSTRAINT facilities_two_person CHECK (
  status <> 'approved'
  OR (
    checked_by IS NOT NULL
    AND reviewed_by IS NOT NULL
    AND checked_by <> reviewed_by
  )
) NOT VALID;