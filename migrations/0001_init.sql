CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS users (
  id BIGSERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  email TEXT UNIQUE NOT NULL,
  password_hash TEXT NOT NULL,
  points BIGINT DEFAULT 0,
  level INT DEFAULT 1,
  current_streak INT DEFAULT 0,
  last_checkin_at TIMESTAMP WITH TIME ZONE,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE TABLE IF NOT EXISTS checkins (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
  checked_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
  source TEXT,
  points_awarded INT NOT NULL,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE TABLE IF NOT EXISTS badges (
  id BIGSERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  description TEXT,
  condition_type TEXT NOT NULL,
  condition_value INT,
  icon TEXT,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE TABLE IF NOT EXISTS user_badges (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
  badge_id BIGINT REFERENCES badges(id) ON DELETE CASCADE,
  awarded_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  UNIQUE (user_id, badge_id)
);

INSERT INTO badges (name, description, condition_type, condition_value, icon)
VALUES
  ('First Check-in', 'Badge awarded at first check-in', 'first_checkin', 1, 'first.svg')
ON CONFLICT DO NOTHING;

INSERT INTO badges (name, description, condition_type, condition_value, icon)
VALUES
  ('7-Day Streak', 'Complete 7 days in a row', 'streak', 7, 'streak7.svg')
ON CONFLICT DO NOTHING;

INSERT INTO badges (name, description, condition_type, condition_value, icon)
VALUES
  ('100 Points', 'Collect 100 points', 'total_points', 100, '100pts.svg')
ON CONFLICT DO NOTHING;
