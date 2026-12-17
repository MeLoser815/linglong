# 商户分佣模式网站 · Demo

本地开发于本机 box（`/workspace/commission-site`）。本次后端完善未改前端，也未推送远程。

## 业务假设（用户未写全处，可再改）

- 角色：平台管理员、商户、推广代理；代理有上下级（`parent_id` / `path`）与等级（`grade`：1 普通 / 2 银牌 / 3 金牌）。
- **代理模式（agent）**：按推广链路距离分佣。订单直推代理拿一级比例，其上级拿二级，再上级拿三级。默认 L1 8% / L2 3% / L3 1%，可配置。
- **等级模式（level）**：只给订单上的直推代理发佣，比例由其 `grade` 决定。默认普通 5% / 银牌 8% / 金牌 12%，可配置。不沿上下级分摊。
- 商户与订单都有 `commission_mode`；订单支付时按订单上的模式计算（创建时可省略，默认继承商户模式）。
- 商户入驻申请可匿名提交；同一手机号同时只能有一条 `pending`。审核通过创建正式商户并带上所选模式与推荐代理；已审核不可再审。
- 佣金：同步 + asynq 异步均可触发；`idempotency_key = order:{id}:agent:{id}:mode:{mode}:tier:{n}` 保证不重复入账。
- 演示账号：`admin` / `admin123`。

## 本机实测版本

| 组件 | 版本 |
| --- | --- |
| Go | 1.27.5 |
| Gin | v1.12.0 |
| GORM | v1.31.2 |
| shopspring/decimal | v1.6.0 |
| asynq | v0.26.0 |
| golang-migrate | v4.20.1 |
| MySQL | 8.4（Docker `commission-mysql`） |
| Redis | 本机 |

## 本地启动

```bash
/workspace/commission-site/scripts/start-local.sh
# 或：
# sudo docker start commission-mysql
# redis-server --daemonize yes --bind 127.0.0.1
# cd backend && go build -o ./bin/server ./cmd/server && ./bin/server
```

- 后端：http://127.0.0.1:8080
- 健康检查：`GET /api/health`
- Swagger：仍为占位；接口说明以本文为准。

## 迁移

- `000001_init`：初版表
- `000002_modes_applications`：商户/订单 `commission_mode`、代理 `grade`、规则 `mode`、`merchant_applications`、等级模式默认规则
- `000003_personal_mgmt`：操作日志、上级迁移历史
- `000004_invite_rate`：用户邀请码、代理个人费率；种子会为代理补登录账号（agent01…，演示密码 agent123，默认无邀请码）

已有库启动时会自动 Up；不要改已发布的旧迁移。

### 个人中心邀请码与上级迁移

- 邀请码挂在登录账号上，默认未开启；个人中心可开启 / 更改 / 关闭。已开启时邀请码唯一，保存为 4–20 位大写字母或数字。
- 上级迁移指定新上级时，需同时填写上级登录账号与其邀请码；也可选择迁为顶级。
- 新上级个人费率必须 ≥ 被迁移代理费率（相等允许）。迁为顶级不做费率比较。
- 代理管理列表展示账号与费率；新建代理会同步创建 agent 角色账号。

## 主要 API

统一响应：`{ "code": 0, "data": ... }`；错误为 `{ "code": httpStatus, "message": "..." }`。  
分页：`data.list / total / page / page_size`。  
除特别说明外需 `Authorization: Bearer <token>`。

### 认证

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | /api/auth/login | `{username,password}` |
| GET | /api/auth/me | 当前用户（含 invite_code_enabled / invite_code） |
| PUT | /api/profile/invite-code | 开启/更改/关闭邀请码：{enabled, invite_code?} |

### 商户入驻申请

| 方法 | 路径 | 权限 | 说明 |
| --- | --- | --- | --- |
| POST | /api/merchant-applications | 公开 | 提交：`name, contact_name, contact_phone`；可选 `referrer_agent_id, commission_mode, remark` |
| GET | /api/merchant-applications | 管理员 | 列表：`status, keyword, page, page_size` |
| GET | /api/merchant-applications/:id | 管理员 | 详情 |
| POST | /api/merchant-applications/:id/approve | 管理员 | 通过并创建商户 |
| POST | /api/merchant-applications/:id/reject | 管理员 | `{ "reason": "..." }` |

### 分佣模式与规则

| 方法 | 路径 | 权限 | 说明 |
| --- | --- | --- | --- |
| GET | /api/commission-modes | 登录 | 两种模式说明 + 各自规则 |
| GET | /api/rules | 登录 | 规则列表；`?mode=agent\|level` |
| PUT | /api/rules/:id | 管理员 | 更新 `name/rate/description/status`（rate 为 0~1 小数） |

### 订单

| 方法 | 路径 | 权限 | 说明 |
| --- | --- | --- | --- |
| GET | /api/orders | 登录 | 分页列表。筛选：`status, commission_mode, merchant_id, agent_id, keyword/order_no, paid_from, paid_to, page, page_size`。返回含 `merchant_name, agent_name, commission_mode` |
| GET | /api/orders/:id | 登录 | 详情 + `commissions` 流水 |
| POST | /api/orders | 管理员 | 创建：`merchant_id, amount`；可选 `order_no, agent_id, commission_mode, pay_now` |
| POST | /api/orders/:id/pay | 管理员 | 标记已支付并触发对应模式佣金计算 |

### 其它只读（初版保留）

`GET /api/merchants`、`/agents`、`/commissions`、`/settlements`、`/dashboard/stats`

## 调用示例

```bash
# 登录
TOKEN=$(curl -s -X POST http://127.0.0.1:8080/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin123"}' | jq -r .data.token)

# 公开提交入驻
curl -s -X POST http://127.0.0.1:8080/api/merchant-applications \
  -H 'Content-Type: application/json' \
  -d '{"name":"测试店","contact_name":"王五","contact_phone":"13700001111","commission_mode":"agent"}'

# 审核列表
curl -s "http://127.0.0.1:8080/api/merchant-applications?status=pending" -H "Authorization: Bearer $TOKEN"

# 模式与规则
curl -s http://127.0.0.1:8080/api/commission-modes -H "Authorization: Bearer $TOKEN"

# 订单列表（按模式）
curl -s "http://127.0.0.1:8080/api/orders?commission_mode=level&page=1" -H "Authorization: Bearer $TOKEN"

# 创建并支付一笔代理模式订单
curl -s -X POST http://127.0.0.1:8080/api/orders \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"merchant_id":1,"agent_id":3,"amount":"1000.00","commission_mode":"agent","pay_now":true}'
```

## 测试

```bash
# 需本机 MySQL 库 commission_test（脚本/文档假设与业务库同账号）
sudo docker exec commission-mysql mysql -uroot -prootpass \
  -e "CREATE DATABASE IF NOT EXISTS commission_test; GRANT ALL ON commission_test.* TO 'commission'@'%';"
cd backend && go test ./internal/worker/ ./internal/handlers/ -count=1
```

覆盖：入驻提交/通过/拒绝/重复审核、代理模式链路分佣、等级模式按 grade 分佣、订单列表筛选分页、佣金幂等。

## 目录

- `backend/` Go 服务（Gin + GORM + asynq + migrate）
- `frontend/` Vue 3（本次未改）
- `nginx/`、`docker-compose.yml`

## 未完成 / 已知限制

- 前端尚未对接入驻审核、模式配置、订单创建/支付等新接口
- 未做真实结算打款；Swagger 仍为占位
- 商户/代理端登录未单独拆分（演示仅管理员）
- 已有演示库若在升级前用旧算法算过佣金，流水不会自动重算；新支付订单走新规则。可清空库后重启以全量重 seed
