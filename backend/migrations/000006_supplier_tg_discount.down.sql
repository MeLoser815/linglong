ALTER TABLE merchants
  DROP COLUMN discount_percent,
  DROP COLUMN tg_account;

ALTER TABLE merchant_applications
  DROP COLUMN discount_percent,
  DROP COLUMN tg_account;
