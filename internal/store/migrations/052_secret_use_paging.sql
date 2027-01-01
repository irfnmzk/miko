CREATE INDEX secret_uses_by_owner_created_id ON secret_uses (owner_id, created_at DESC, id DESC);
