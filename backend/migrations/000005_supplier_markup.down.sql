DROP TABLE IF EXISTS products;
DELETE FROM system_settings WHERE setting_key IN ('global_markup_rate', 'platform_default_agent_rate');
DROP TABLE IF EXISTS system_settings;
ALTER TABLE merchants DROP COLUMN markup_rate;
