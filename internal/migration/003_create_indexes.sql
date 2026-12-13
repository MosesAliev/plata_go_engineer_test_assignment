CREATE INDEX quotations_pending ON quotations (id) WHERE status = 'pending';
CREATE INDEX quotations_last_ready ON quotations (code, updated_at DESC, id DESC) WHERE status = 'ready';
