-- 菜单权限改为全局设置：所有普通用户共用一份可见菜单，初始仅「个人中心」
CREATE TABLE IF NOT EXISTS global_menu_permissions (
  menu_key VARCHAR(32) NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (menu_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT IGNORE INTO global_menu_permissions (menu_key) VALUES ('profile');

-- 移除按账号分配的旧结构（按账号的演示数据不带入全局设置）
DROP TABLE IF EXISTS user_menu_permissions;
ALTER TABLE users DROP COLUMN menu_permissions_customized;
