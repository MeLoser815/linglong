-- 供货商加价、商品指定价格、平台默认代理费率
ALTER TABLE merchants
  ADD COLUMN markup_rate DECIMAL(10,6) NULL COMMENT '单独加价率；NULL=跟随统一加价' AFTER referrer_agent_id;

CREATE TABLE IF NOT EXISTS system_settings (
  setting_key VARCHAR(64) NOT NULL PRIMARY KEY,
  setting_value VARCHAR(255) NOT NULL,
  description VARCHAR(255) NOT NULL DEFAULT '',
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT INTO system_settings (setting_key, setting_value, description) VALUES
  ('global_markup_rate', '0.300000', '供货商统一加价率，默认 0.3（即 30%）'),
  ('platform_default_agent_rate', '0.200000', '平台管理员直属下级代理默认费率')
ON DUPLICATE KEY UPDATE setting_key = setting_key;

CREATE TABLE IF NOT EXISTS products (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  merchant_id BIGINT UNSIGNED NOT NULL,
  name VARCHAR(128) NOT NULL,
  cost_price DECIMAL(18,2) NOT NULL COMMENT '供货价',
  specified_price DECIMAL(18,2) NULL COMMENT '指定售价；NULL=按加价计算',
  status TINYINT NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  INDEX idx_products_merchant (merchant_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
