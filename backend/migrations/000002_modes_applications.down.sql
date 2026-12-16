DROP TABLE IF EXISTS merchant_applications;

ALTER TABLE commission_ledgers DROP COLUMN mode;

ALTER TABLE orders DROP INDEX idx_orders_mode;
ALTER TABLE orders DROP COLUMN commission_mode;

ALTER TABLE commission_rules DROP INDEX idx_rules_mode_level;
DELETE FROM commission_rules WHERE mode = 'level';
ALTER TABLE commission_rules DROP COLUMN mode;

ALTER TABLE agents DROP COLUMN grade;

ALTER TABLE merchants DROP INDEX idx_merchants_referrer;
ALTER TABLE merchants DROP COLUMN referrer_agent_id;
ALTER TABLE merchants DROP COLUMN commission_mode;
