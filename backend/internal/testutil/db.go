package testutil

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/meloser815/commission-site/internal/models"
	"github.com/shopspring/decimal"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func OpenTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := env("TEST_MYSQL_DSN", "commission:commission@tcp(127.0.0.1:3306)/commission_test?charset=utf8mb4&parseTime=True&loc=Local")
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Skipf("skip tests: mysql unavailable: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil { t.Skip(err) }
	if err := sqlDB.Ping(); err != nil {
		t.Skipf("skip tests: mysql ping: %v", err)
	}
	resetSchema(t, db)
	return db
}

func resetSchema(t *testing.T, db *gorm.DB) {
	t.Helper()
	tables := []string{
		"agent_migrations", "operation_logs", "merchant_applications", "products", "system_settings", "commission_ledgers", "balance_logs", "agent_balances",
		"global_menu_permissions", "settlements", "orders", "commission_rules", "agents", "merchants", "users",
	}
	_ = db.Exec("SET FOREIGN_KEY_CHECKS=0").Error
	for _, tb := range tables {
		_ = db.Exec("DROP TABLE IF EXISTS " + tb).Error
	}
	_ = db.Exec("SET FOREIGN_KEY_CHECKS=1").Error
	if err := db.AutoMigrate(
		&models.User{}, &models.Merchant{}, &models.Agent{}, &models.CommissionRule{},
		&models.Order{}, &models.CommissionLedger{}, &models.BalanceLog{}, &models.AgentBalance{},
		&models.Settlement{}, &models.MerchantApplication{}, &models.SystemSetting{}, &models.Product{}, &models.OperationLog{}, &models.AgentMigration{}, &models.GlobalMenuPermission{},
	); err != nil {
		t.Fatalf("automigrate: %v", err)
	}
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" { return v }
	return def
}

func SeedRules(db *gorm.DB) {
	rules := []models.CommissionRule{
		{Name: "L1", Mode: models.ModeAgent, Level: 1, Rate: decimal.RequireFromString("0.08"), Status: 1},
		{Name: "L2", Mode: models.ModeAgent, Level: 2, Rate: decimal.RequireFromString("0.03"), Status: 1},
		{Name: "L3", Mode: models.ModeAgent, Level: 3, Rate: decimal.RequireFromString("0.01"), Status: 1},
		{Name: "G1", Mode: models.ModeLevel, Level: 1, Rate: decimal.RequireFromString("0.05"), Status: 1},
		{Name: "G2", Mode: models.ModeLevel, Level: 2, Rate: decimal.RequireFromString("0.08"), Status: 1},
		{Name: "G3", Mode: models.ModeLevel, Level: 3, Rate: decimal.RequireFromString("0.12"), Status: 1},
	}
	for _, r := range rules {
		if err := db.Create(&r).Error; err != nil { panic(fmt.Sprintf("seed rules: %v", err)) }
	}
}

func PaidOrder(db *gorm.DB, no string, mid, aid uint64, mode, amount string) models.Order {
	now := time.Now()
	o := models.Order{
		OrderNo: no, MerchantID: mid, AgentID: &aid, CommissionMode: mode,
		Amount: decimal.RequireFromString(amount), Status: "paid", PaidAt: &now,
	}
	if err := db.Create(&o).Error; err != nil { panic(err) }
	return o
}
