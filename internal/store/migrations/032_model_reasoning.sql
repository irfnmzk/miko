ALTER TABLE endpoint_models ADD COLUMN reasoning_levels TEXT NOT NULL DEFAULT '';
ALTER TABLE endpoint_models ADD COLUMN reasoning_toggle INTEGER NOT NULL DEFAULT 0;
ALTER TABLE endpoint_models ADD COLUMN interleaved TEXT NOT NULL DEFAULT '';
