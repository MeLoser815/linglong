package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/meloser815/commission-site/internal/config"
	"github.com/meloser815/commission-site/internal/database"
	"github.com/meloser815/commission-site/internal/handlers"
	"github.com/meloser815/commission-site/internal/middleware"
	"github.com/meloser815/commission-site/internal/seed"
	"github.com/meloser815/commission-site/internal/worker"
	_ "github.com/meloser815/commission-site/docs"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title 商户分佣系统 API
// @version 0.3
// @description 商户分佣模式网站（入驻申请 / 代理模式 / 等级模式 / 订单 / 个人管理）
// @host localhost:8080
// @BasePath /api
func main() {
	cfgPath := os.Getenv("CONFIG_PATH")
	if cfgPath == "" {
		cfgPath = filepath.Join("configs", "config.yaml")
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	if err := runMigrate(cfg.MySQL.DSN); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	db, err := database.Connect(cfg.MySQL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}

	asynqSrv, asynqClient := worker.Start(db, cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
	defer asynqSrv.Shutdown()
	defer asynqClient.Close()

	if cfg.Seed.Enabled {
		if err := seed.Run(db, asynqClient); err != nil {
			log.Fatalf("seed: %v", err)
		}
	}

	gin.SetMode(cfg.Server.Mode)
	r := gin.Default()
	r.Use(middleware.CORS())

	authH := &handlers.AuthHandler{DB: db, JWTSecret: cfg.JWT.Secret, ExpireHours: cfg.JWT.ExpireHours}
	dashH := &handlers.DashboardHandler{DB: db}
	crudH := &handlers.CRUDHandler{DB: db}
	appH := &handlers.ApplicationHandler{DB: db}
	merchantH := &handlers.MerchantHandler{DB: db}
	productH := &handlers.ProductHandler{DB: db}
	settingsH := &handlers.SettingsHandler{DB: db}
	orderH := &handlers.OrderHandler{DB: db, Asynq: asynqClient}
	ruleH := &handlers.RuleHandler{DB: db}
	profileH := &handlers.ProfileHandler{DB: db}
	agentManageH := &handlers.AgentManageHandler{DB: db}
	agentMigrateH := &handlers.AgentMigrateHandler{DB: db}
	oplogH := &handlers.OperationLogHandler{DB: db}
	permH := &handlers.PermissionHandler{DB: db}
	menu := func(keys ...string) gin.HandlerFunc { return handlers.RequireMenu(db, keys...) }

	api := r.Group("/api")
	{
		api.POST("/auth/login", authH.Login)
		api.GET("/health", func(c *gin.Context) { handlers.OK(c, gin.H{"status": "ok", "demo": true}) })
		api.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

		// 商户入驻申请：提交公开
		api.POST("/merchant-applications", appH.Submit)

		authz := api.Group("")
		authz.Use(middleware.JWT(cfg.JWT.Secret))
		{
			authz.GET("/auth/me", profileH.Me)
			// 以下接口按菜单权限校验（管理员不受限）；/auth/me 用于获取自身菜单，始终可用
			authz.PUT("/profile", menu("profile"), profileH.Update)
			authz.PUT("/profile/password", menu("profile"), profileH.ChangePassword)
			authz.PUT("/profile/invite-code", menu("profile"), profileH.UpdateInviteCode)
			authz.GET("/dashboard/stats", menu("dashboard"), dashH.Stats)
			authz.GET("/merchants", menu("merchants"), merchantH.List)
			authz.GET("/merchants/:id", menu("merchants"), merchantH.Detail)
			authz.GET("/settings", menu("merchants", "agent-manage"), settingsH.Get)
			authz.GET("/agents", menu("agents"), crudH.Agents)
			authz.GET("/commissions", menu("commissions"), crudH.Commissions)
			authz.GET("/settlements", menu("settlements"), crudH.Settlements)

			// 规则（读）
			authz.GET("/rules", menu("rules"), ruleH.List)
			authz.GET("/commission-modes", menu("rules"), ruleH.Modes)

			// 订单列表/详情
			authz.GET("/orders", menu("orders"), orderH.List)
			authz.GET("/orders/:id", menu("orders"), orderH.Detail)

			// 原本仅管理员可读的页面接口：管理员可用，或被分配了对应菜单的账号可用
			authz.GET("/merchant-applications", menu("applications"), appH.List)
			authz.GET("/merchant-applications/:id", menu("applications"), appH.Detail)
			authz.GET("/merchants/:id/products", menu("merchants"), productH.List)
			authz.GET("/agents/manage", menu("agent-manage"), agentManageH.List)
			authz.GET("/agents/options", menu("agent-manage", "agent-migrate"), agentManageH.Options)
			authz.GET("/agent-migrations", menu("agent-migrate"), agentMigrateH.History)
			authz.GET("/operation-logs", menu("operation-logs"), oplogH.List)

			admin := authz.Group("")
			admin.Use(middleware.AdminOnly())
			{
				admin.POST("/merchant-applications/:id/approve", appH.Approve)
				admin.POST("/merchant-applications/:id/reject", appH.Reject)

				admin.POST("/merchants", merchantH.Create)
				admin.PUT("/merchants/:id", merchantH.Update)
				admin.POST("/merchants/:id/markup", merchantH.SetMarkup)
				admin.POST("/merchants/:id/products", productH.Create)
				admin.PUT("/merchants/:id/products/:productId", productH.Update)
				admin.DELETE("/merchants/:id/products/:productId", productH.Delete)
				admin.POST("/merchants/:id/products/preview-price", productH.PreviewPrice)

				admin.PUT("/settings", settingsH.Update)

				admin.POST("/orders", orderH.Create)
				admin.POST("/orders/:id/pay", orderH.Pay)

				admin.PUT("/rules/:id", ruleH.Update)

				// 代理管理
				admin.POST("/agents", agentManageH.Create)
				admin.PUT("/agents/:id", agentManageH.Update)
				admin.POST("/agents/:id/status", agentManageH.SetStatus)

				// 上级迁移
				admin.POST("/agent-migrations/preview", agentMigrateH.Preview)
				admin.POST("/agent-migrations", agentMigrateH.Execute)

				// 权限分配（仅管理员）
				admin.GET("/permissions/menus", permH.Menus)
				admin.GET("/permissions/accounts", permH.Accounts)
				admin.PUT("/permissions/accounts/:id", permH.Save)
			}
		}
	}

	log.Printf("server listening on %s", cfg.Server.Addr)
	if err := r.Run(cfg.Server.Addr); err != nil {
		log.Fatal(err)
	}
}

func runMigrate(dsn string) error {
	migDSN := "mysql://" + dsn
	m, err := migrate.New("file://migrations", migDSN)
	if err != nil {
		return err
	}
	defer m.Close()
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return err
	}
	return nil
}
