BEGIN;
ALTER TABLE quotations ADD COLUMN status text;
-- Existing placeholder rows are not work requests.
UPDATE quotations SET status = CASE WHEN price IS NOT NULL AND updated_at IS NOT NULL
    THEN 'ready' ELSE 'failed' END, code = upper(trim(code));
ALTER TABLE quotations
    ALTER COLUMN status SET DEFAULT 'pending',
    ALTER COLUMN status SET NOT NULL,
    ADD CHECK (status IN ('pending', 'ready', 'failed')),
    ADD CHECK (status <> 'ready' OR (price IS NOT NULL AND updated_at IS NOT NULL)),
    ALTER COLUMN updated_at TYPE timestamptz USING updated_at AT TIME ZONE 'UTC',
    ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC',
    ALTER COLUMN created_at SET DEFAULT now();
COMMIT;
