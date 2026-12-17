ALTER TABLE users
  ADD COLUMN menu_permissions_customized TINYINT(1) NOT NULL DEFAULT 0 COMMENT '0=未分配过，非管理员默认仅个人中心；1=按 user_menu_permissions 中的记录' AFTER invite_code;

CREATE TABLE IF NOT EXISTS user_menu_permissions (
  user_id BIGINT UNSIGNED NOT NULL,
  menu_key VARCHAR(32) NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (user_id, menu_key),
  CONSTRAINT fk_user_menu_permissions_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

DROP TABLE IF EXISTS global_menu_permissions;
