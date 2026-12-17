-- 邀请码（登录账号）与代理个人费率
ALTER TABLE users
  ADD COLUMN invite_code VARCHAR(20) NULL AFTER status,
  ADD UNIQUE INDEX uk_users_invite_code (invite_code);

ALTER TABLE agents
  ADD COLUMN rate DECIMAL(10,6) NOT NULL DEFAULT 0.050000 AFTER grade;

-- 按等级模式默认费率初始化：普通 5% / 银牌 8% / 金牌 12%
UPDATE agents SET rate = CASE grade
  WHEN 2 THEN 0.080000
  WHEN 3 THEN 0.120000
  ELSE 0.050000
END;
