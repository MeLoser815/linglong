-- 供货商 TG 号与优惠比例（旧数据允许为空）
ALTER TABLE merchant_applications
  ADD COLUMN tg_account VARCHAR(64) NULL COMMENT '供货商 TG 号（不含 @）' AFTER contact_phone,
  ADD COLUMN discount_percent DECIMAL(5,2) NULL COMMENT '供货商自填优惠比例 0~100' AFTER tg_account;

ALTER TABLE merchants
  ADD COLUMN tg_account VARCHAR(64) NULL COMMENT '供货商 TG 号（不含 @）' AFTER contact_phone,
  ADD COLUMN discount_percent DECIMAL(5,2) NULL COMMENT '供货商自填优惠比例 0~100' AFTER tg_account;
