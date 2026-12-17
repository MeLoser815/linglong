ALTER TABLE agents DROP COLUMN rate;
ALTER TABLE users DROP INDEX uk_users_invite_code, DROP COLUMN invite_code;
