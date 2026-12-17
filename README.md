# 玲珑分佣

商户（供货商）分佣后台。后端 Go，前端 Vue 3，数据库 MySQL 8.4，队列 Redis。

## 功能

- 供货商可以公开申请入驻，管理员也可以在后台手动添加。手动添加直接生效，申请需要管理员通过或拒绝，拒绝要写原因。
- 公开申请必须填写 TG 号和优惠比例。优惠比例由供货商自己填写，界面显示为「优惠50%」。
- 供货商没有等级，也不参与分佣。
- 加价分三层：统一加价默认 30%；可以给某一个供货商单独加价；也可以给某一个供货商的某一个商品指定售价。售价优先用指定价格，其次用该供货商的单独加价，都没有时用统一加价。
- 代理用个人费率区分，费率是管理员设置的小数，例如 0.2、0.3、0.4，不是百分比。平台直属的新代理，不填费率时默认 0.2。有上级的代理必须填写费率，且不能高于上级费率。
- 个人中心可以开启、更改或关闭邀请码，默认未开启。上级迁移需要同时填写上级登录账号和该上级的邀请码。新上级的费率必须大于或等于被迁移代理自己的费率。
- 权限分配是全局设置。管理员用树状勾选决定普通用户能看到哪些菜单，所有普通用户共用这一份。默认只开放个人中心。管理员始终能看到全部菜单。权限分配本身不能开放给普通用户。

分佣计算仍按原有的代理模式和等级模式规则，不按代理个人费率计算。

## 演示账号

- 管理员：`admin` / `admin123`
- 代理：`agent01` 到 `agent08`，密码 `agent123`

## 本机实测版本

| 组件 | 版本 |
| --- | --- |
| Go | 1.27.5 |
| Gin | v1.12.0 |
| GORM | v1.31.2 |
| shopspring/decimal | v1.6.0 |
| asynq | v0.26.0 |
| golang-migrate | v4.20.1 |
| MySQL | 8.4 |
| Redis | 本机 |

## 本地启动

```bash
scripts/start-local.sh
```

- 前端：http://127.0.0.1:5173
- 后端：http://127.0.0.1:8080
- 健康检查：`GET /api/health`

## 迁移

- `000001_init`：初版表
- `000002_modes_applications`：分佣模式、等级规则、入驻申请
- `000003_personal_mgmt`：操作日志、上级迁移历史
- `000004_invite_rate`：邀请码、代理个人费率
- `000005_supplier_markup`：统一加价、单独加价、商品指定售价、平台直属代理默认费率
- `000006_supplier_tg_discount`：供货商 TG 号与优惠比例
- `000007_menu_permissions`：按账号的菜单权限（已被 000008 替换）
- `000008_global_menu_permissions`：普通用户共用的全局可见菜单，初始仅个人中心

已有库启动时会自动升级。不要改已经发布的旧迁移。

## 主要 API

统一响应：`{ "code": 0, "data": ... }`。错误为 `{ "code": httpStatus, "message": "..." }`。
除公开接口外，需要 `Authorization: Bearer <token>`。

### 认证与个人中心

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | /api/auth/login | `{username,password}` |
| GET | /api/auth/me | 当前用户，含邀请码和可见菜单 |
| PUT | /api/profile | 修改显示名 |
| PUT | /api/profile/password | 修改密码 |
| PUT | /api/profile/invite-code | 开启、更改或关闭邀请码 |

### 供货商与入驻

| 方法 | 路径 | 权限 | 说明 |
| --- | --- | --- | --- |
| POST | /api/merchant-applications | 公开 | 提交申请，需填写 TG 号和优惠比例 |
| GET | /api/merchant-applications | 已开放入驻审核菜单 | 申请列表 |
| POST | /api/merchant-applications/:id/approve | 管理员 | 通过并创建供货商 |
| POST | /api/merchant-applications/:id/reject | 管理员 | 拒绝，需写原因 |
| GET | /api/merchants | 已开放供货商管理菜单 | 供货商列表 |
| POST | /api/merchants | 管理员 | 手动添加供货商 |
| POST | /api/merchants/:id/markup | 管理员 | 设置或清除单独加价 |
| GET | /api/merchants/:id/products | 已开放供货商管理菜单 | 商品列表 |
| POST | /api/merchants/:id/products | 管理员 | 新增商品 |
| PUT | /api/settings | 管理员 | 统一加价、平台直属代理默认费率 |

### 代理、迁移与权限

| 方法 | 路径 | 权限 | 说明 |
| --- | --- | --- | --- |
| GET | /api/agents/manage | 已开放代理管理菜单 | 代理列表 |
| POST | /api/agents | 管理员 | 新建代理 |
| PUT | /api/agents/:id | 管理员 | 修改代理 |
| POST | /api/agent-migrations | 管理员 | 上级迁移 |
| GET | /api/operation-logs | 已开放操作日志菜单 | 操作日志 |
| GET | /api/permissions/global | 管理员 | 读取普通用户全局可见菜单 |
| PUT | /api/permissions/global | 管理员 | 保存普通用户全局可见菜单 |

### 订单与分佣

| 方法 | 路径 | 权限 | 说明 |
| --- | --- | --- | --- |
| GET | /api/orders | 已开放订单菜单 | 订单列表 |
| POST | /api/orders | 管理员 | 创建订单 |
| POST | /api/orders/:id/pay | 管理员 | 标记已支付并计算佣金 |
| GET | /api/rules | 已开放分佣规则菜单 | 规则列表 |
| PUT | /api/rules/:id | 管理员 | 更新规则 |

## 目录

- `backend/`：Go 服务
- `frontend/`：Vue 3 前端
- `nginx/`、`docker-compose.yml`：部署配置
- `scripts/start-local.sh`：本地启动

## 已知限制

- 未做真实结算打款
- 普通用户打开已开放的菜单时，看到的是该页面的全部数据，没有按本人过滤
- 审核、加价、改代理等修改操作仍然只有管理员能做
- 已有演示库里的历史佣金流水不会因为规则变化自动重算
