package repository

var updateQuote = `
INSERT INTO quotations (code, price, created_at, updated_at)
VALUES ($1, $2, CURRENT_TIMESTAMP, $3)
RETURNING id;
`

const getUpdateById = `
SELECT price::text, updated_at
FROM quotations
WHERE id = $1
  AND price IS NOT NULL
  AND updated_at IS NOT NULL;
`

const getLastQuote = `
SELECT price, updated_at FROM quotations
WHERE upper(trim(code)) = $1 AND price IS NOT NULL AND updated_at IS NOT NULL
ORDER BY updated_at DESC, id DESC
LIMIT 1;
`
