# 商户分佣模式网站 · 初版（Demo）

本地开发于本机 box（`/workspace/commission-site`），未推送远程仓库。

## 业务假设（用户尚未最终确认）

- 角色：平台管理员、商户、推广代理；代理支持上下级关系。
- 数据实体：用户/角色、商户、代理及关系、分佣规则、订单、佣金流水、账户余额变动、结算单。
- 佣金计算与结算：通过 Redis + asynq 异步处理；以 `idempotency_key` 保证幂等；每笔佣金留流水并更新余额。
- 分佣规则初版：按代理层级固定比例（L1 8% / L2 3% / L3 1%），可后续改为可配置策略。
- 前端页面：登录、数据总览、商户、代理关系、订单、佣金流水、结算单、分佣规则。
- 演示账号：`admin` / `admin123`。界面标注 Demo / 演示数据。

## 本机实测版本

| 组件 | 版本 |
| --- | --- |
| Go | 1.27.5（已升级确认） |
| Gin | v1.12.0 |
| GORM | v1.31.2 |
| shopspring/decimal | v1.6.0 |
| asynq | v0.26.0 |
| Viper | v1.21.0 |
| golang-migrate | v4.20.1 |
| swaggo/gin-swagger | v1.6.1 |
| MySQL | 8.4.13（Docker 镜像 `mysql:8.4`） |
| Redis | 8.0.2（本机 apt） |
| Vue | 3.5.x |
| Vite | 8.4.x |
| Tailwind CSS | 4.3.x |
| @tanstack/vue-table | 8.21.x（v9 API 变动较大，初版采用稳定 v8） |
| @unovis/vue | 1.8.x |
| @lucide/vue | 1.92.x |
| motion-v / gsap | 2.14.x / 3.15.x |
| Pinia / Axios / vue-router | 4.x / 1.22.x / 4.6.x |

## 本地启动

```bash
/workspace/commission-site/scripts/start-local.sh
# 或手动：
# 1) MySQL：sudo docker start commission-mysql
# 2) Redis：redis-server --daemonize yes --bind 127.0.0.1
# 3) 后端：cd backend && go run ./cmd/server
# 4) 前端：cd frontend && npm run dev -- --host 0.0.0.0 --port 5173
```

- 前端：http://127.0.0.1:5173
- 后端：http://127.0.0.1:8080
- 健康检查：GET /api/health
- Swagger：http://127.0.0.1:8080/api/swagger/index.html（初版为占位文档）

## Docker Compose

已提供 `docker-compose.yml` + Nginx。后端容器请使用 `configs/config.docker.yaml`（DSN 指向服务名 `mysql` / `redis`）。

```bash
cd /workspace/commission-site
sudo docker compose up -d --build
```

前端容器映射 `8088:80`。

## 目录

- `backend/` Go 服务（Gin + GORM + asynq + migrate）
- `frontend/` Vue 3 前端（shadcn 风格组件 + Tailwind + Unovis + TanStack Table）
- `nginx/` Nginx 示例配置
- 截图：`/workspace/commission-site-screenshots/`

## 已实现（初版）

- 登录（JWT）
- 数据总览（指标卡、近 7 日趋势、层级分佣占比）
- 商户 / 代理关系 / 订单 / 佣金流水 / 结算单 / 分佣规则列表或卡片
- 演示数据自动 seed
- 佣金按代理链路计算，幂等写入流水与余额

## 未完成 / 已知限制

- 未做真实结算打款流程与后台写操作（增删改）表单
- 商户/代理登录端尚未单独区分（演示仅管理员）
- Swagger 为占位，未生成完整接口注释文档
- TanStack Table 使用 v8（非最新 v9）
