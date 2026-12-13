package repository

const createQuote = `INSERT INTO quotations (code) VALUES ($1) RETURNING id`
const nextPending = `SELECT id, code FROM quotations WHERE status = 'pending' ORDER BY id LIMIT 1`
const updateQuote = `UPDATE quotations SET price = $2, updated_at = $3, status = 'ready' WHERE id = $1 AND status = 'pending'`
const failQuote = `UPDATE quotations SET status = 'failed' WHERE id = $1 AND status = 'pending'`
const getUpdateById = `SELECT status, price, updated_at FROM quotations WHERE id = $1`

const getLastQuote = `
SELECT price, updated_at FROM quotations
WHERE code = $1 AND status = 'ready'
ORDER BY updated_at DESC, id DESC LIMIT 1`
