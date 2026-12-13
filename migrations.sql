BEGIN;

CREATE TABLE IF NOT EXISTS quotations (
    id    bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    price numeric(20, 10),
    code  text NOT NULL,
    created_at timestamp,
    updated_at timestamp
);

ALTER TABLE quotations ADD COLUMN status text;
-- Фоновый обработчик не должен брать в работу старые строки-заглушки.
UPDATE quotations
SET status = CASE WHEN price IS NOT NULL AND updated_at IS NOT NULL
                  THEN 'ready' ELSE 'failed' END,
    code = upper(trim(code));

ALTER TABLE quotations
    ALTER COLUMN status SET DEFAULT 'pending',
    ALTER COLUMN status SET NOT NULL,
    ADD CHECK (status IN ('pending', 'ready', 'failed')),
    ADD CHECK (status <> 'ready' OR (price IS NOT NULL AND updated_at IS NOT NULL)),
    ALTER COLUMN updated_at TYPE timestamptz USING updated_at AT TIME ZONE 'UTC',
    ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC',
    ALTER COLUMN created_at SET DEFAULT now();

CREATE INDEX quotations_pending ON quotations (id) WHERE status = 'pending';
CREATE INDEX quotations_last_ready ON quotations (code, updated_at DESC, id DESC) WHERE status = 'ready';

COMMIT;
