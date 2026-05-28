ALTER TABLE places
  ADD COLUMN IF NOT EXISTS language_support TEXT[] NOT NULL DEFAULT '{}',
  ADD COLUMN IF NOT EXISTS payment_options TEXT[] NOT NULL DEFAULT '{}';

CREATE INDEX IF NOT EXISTS idx_places_language_support
ON places USING GIN (language_support);
