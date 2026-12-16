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
// @version 0.1
// @description 商户分佣模式网站初版（演示数据）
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

	api := r.Group("/api")
	{
		api.POST("/auth/login", authH.Login)
		api.GET("/health", func(c *gin.Context) { handlers.OK(c, gin.H{"status": "ok", "demo": true}) })
		api.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

		authz := api.Group("")
		authz.Use(middleware.JWT(cfg.JWT.Secret))
		{
			authz.GET("/auth/me", authH.Me)
			authz.GET("/dashboard/stats", dashH.Stats)
			authz.GET("/merchants", crudH.Merchants)
			authz.GET("/agents", crudH.Agents)
			authz.GET("/orders", crudH.Orders)
			authz.GET("/commissions", crudH.Commissions)
			authz.GET("/settlements", crudH.Settlements)
			authz.GET("/rules", crudH.Rules)
		}
	}

	log.Printf("server listening on %s", cfg.Server.Addr)
	if err := r.Run(cfg.Server.Addr); err != nil {
		log.Fatal(err)
	}
}

func runMigrate(dsn string) error {
	// golang-migrate wants mysql://user:pass@tcp(host:port)/db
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
