CREATE TABLE IF NOT EXISTS place_decision_profiles (
  place_id BIGINT PRIMARY KEY REFERENCES places(id),
  intent_tags TEXT[] NOT NULL DEFAULT '{}',
  access_tags TEXT[] NOT NULL DEFAULT '{}',
  scene_tags TEXT[] NOT NULL DEFAULT '{}',
  budget_level TEXT NOT NULL DEFAULT 'unknown',
  audience_tags TEXT[] NOT NULL DEFAULT '{}',
  consensus_score NUMERIC(8, 2) NOT NULL DEFAULT 0,
  freshness_score NUMERIC(8, 2) NOT NULL DEFAULT 0,
  dispute_score NUMERIC(8, 2) NOT NULL DEFAULT 0,
  verified_arrival_score NUMERIC(8, 2) NOT NULL DEFAULT 0,
  rising_score NUMERIC(8, 2) NOT NULL DEFAULT 0,
  veteran_score NUMERIC(8, 2) NOT NULL DEFAULT 0,
  low_dispute_score NUMERIC(8, 2) NOT NULL DEFAULT 0,
  confidence NUMERIC(5, 2) NOT NULL DEFAULT 0,
  evidence JSONB NOT NULL DEFAULT '{}'::jsonb,
  review_status TEXT NOT NULL DEFAULT 'CLEAR',
  review_flags TEXT[] NOT NULL DEFAULT '{}',
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_place_decision_profiles_intent_tags
ON place_decision_profiles USING GIN (intent_tags);

CREATE INDEX IF NOT EXISTS idx_place_decision_profiles_access_tags
ON place_decision_profiles USING GIN (access_tags);

CREATE INDEX IF NOT EXISTS idx_place_decision_profiles_scene_tags
ON place_decision_profiles USING GIN (scene_tags);

CREATE INDEX IF NOT EXISTS idx_place_decision_profiles_audience_tags
ON place_decision_profiles USING GIN (audience_tags);

CREATE INDEX IF NOT EXISTS idx_place_decision_profiles_budget_level
ON place_decision_profiles (budget_level);

CREATE INDEX IF NOT EXISTS idx_place_decision_profiles_scores
ON place_decision_profiles (
  consensus_score DESC,
  freshness_score DESC,
  dispute_score ASC
);
