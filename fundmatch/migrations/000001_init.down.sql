DROP TRIGGER IF EXISTS set_timestamp_preferences ON preferences;
DROP TRIGGER IF EXISTS set_timestamp_funds ON funds;
DROP TRIGGER IF EXISTS set_timestamp_users ON users;

DROP FUNCTION IF EXISTS trigger_set_timestamp();

DROP TABLE IF EXISTS preferences;
DROP TABLE IF EXISTS funds;
DROP TABLE IF EXISTS users;