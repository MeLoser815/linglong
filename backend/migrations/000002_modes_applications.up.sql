-- 商户入驻申请、分佣模式（代理模式 / 等级模式）
ALTER TABLE merchants
  ADD COLUMN commission_mode ENUM('agent','level') NOT NULL DEFAULT 'agent' AFTER contact_phone,
  ADD COLUMN referrer_agent_id BIGINT UNSIGNED NULL AFTER commission_mode,
  ADD INDEX idx_merchants_referrer (referrer_agent_id);

ALTER TABLE agents
  ADD COLUMN grade INT NOT NULL DEFAULT 1 COMMENT '等级模式用：1普通 2银牌 3金牌' AFTER level;

ALTER TABLE commission_rules
  ADD COLUMN mode ENUM('agent','level') NOT NULL DEFAULT 'agent' AFTER name,
  ADD INDEX idx_rules_mode_level (mode, level);

ALTER TABLE orders
  ADD COLUMN commission_mode ENUM('agent','level') NOT NULL DEFAULT 'agent' AFTER agent_id,
  ADD INDEX idx_orders_mode (commission_mode);

ALTER TABLE commission_ledgers
  ADD COLUMN mode VARCHAR(16) NOT NULL DEFAULT 'agent' AFTER merchant_id;

CREATE TABLE IF NOT EXISTS merchant_applications (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(128) NOT NULL,
  contact_name VARCHAR(64) NOT NULL DEFAULT '',
  contact_phone VARCHAR(32) NOT NULL,
  referrer_agent_id BIGINT UNSIGNED NULL,
  commission_mode ENUM('agent','level') NOT NULL DEFAULT 'agent',
  status ENUM('pending','approved','rejected') NOT NULL DEFAULT 'pending',
  reject_reason VARCHAR(255) NOT NULL DEFAULT '',
  reviewer_id BIGINT UNSIGNED NULL,
  reviewed_at DATETIME(3) NULL,
  merchant_id BIGINT UNSIGNED NULL,
  remark VARCHAR(255) NOT NULL DEFAULT '',
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  INDEX idx_app_status (status),
  INDEX idx_app_phone (contact_phone),
  INDEX idx_app_created (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 等级模式默认规则（代理模式沿用已有 level=1/2/3 且 mode=agent 的行）
INSERT INTO commission_rules (name, mode, level, rate, description, status)
SELECT '普通代理佣金', 'level', 1, 0.050000, '等级模式：普通代理拿订单金额 5%', 1
WHERE NOT EXISTS (SELECT 1 FROM commission_rules WHERE mode='level' AND level=1);
INSERT INTO commission_rules (name, mode, level, rate, description, status)
SELECT '银牌代理佣金', 'level', 2, 0.080000, '等级模式：银牌代理拿订单金额 8%', 1
WHERE NOT EXISTS (SELECT 1 FROM commission_rules WHERE mode='level' AND level=2);
INSERT INTO commission_rules (name, mode, level, rate, description, status)
SELECT '金牌代理佣金', 'level', 3, 0.120000, '等级模式：金牌代理拿订单金额 12%', 1
WHERE NOT EXISTS (SELECT 1 FROM commission_rules WHERE mode='level' AND level=3);
