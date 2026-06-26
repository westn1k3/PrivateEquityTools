CREATE OR REPLACE FUNCTION trigger_set_timestamp()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE users (
    id   SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TRIGGER set_timestamp_users
BEFORE UPDATE ON users
FOR EACH ROW EXECUTE FUNCTION trigger_set_timestamp();

CREATE TABLE funds (
    id               SERIAL PRIMARY KEY,
    name             TEXT NOT NULL,
    vintage_year     INTEGER,
    strategy         TEXT,
    asset_class      TEXT,
    industry         TEXT,
    fund_size        NUMERIC,
    geographic_focus TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TRIGGER set_timestamp_funds
BEFORE UPDATE ON funds
FOR EACH ROW EXECUTE FUNCTION trigger_set_timestamp();

CREATE TABLE preferences (
    user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,

    strategies TEXT[],
    asset_classes TEXT[],
    industries TEXT[],
    geographic_focus TEXT[],

    vintage_year_min INTEGER,
    vintage_year_max INTEGER,
    fund_size_min    NUMERIC,
    fund_size_max    NUMERIC,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TRIGGER set_timestamp_preferences
BEFORE UPDATE ON preferences
FOR EACH ROW EXECUTE FUNCTION trigger_set_timestamp();