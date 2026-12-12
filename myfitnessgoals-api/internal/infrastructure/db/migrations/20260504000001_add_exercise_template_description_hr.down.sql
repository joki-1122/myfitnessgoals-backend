-- +migrate Down
UPDATE exercise_templates SET description_hr = '', updated_at = NOW()
WHERE created_by IS NULL AND deleted_at IS NULL;
