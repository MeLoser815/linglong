package worker_test

import (
	"testing"

	"github.com/meloser815/commission-site/internal/models"
	"github.com/meloser815/commission-site/internal/testutil"
	"github.com/meloser815/commission-site/internal/worker"
	"github.com/shopspring/decimal"
)

func TestAgentModeChainCommission(t *testing.T) {
	db := testutil.OpenTestDB(t)
	testutil.SeedRules(db)

	a1 := models.Agent{Name: "总代", Level: 1, Grade: 3, Status: 1}
	if err := db.Create(&a1).Error; err != nil { t.Fatal(err) }
	a2 := models.Agent{Name: "区域", ParentID: &a1.ID, Level: 2, Grade: 2, Status: 1}
	db.Create(&a2)
	a3 := models.Agent{Name: "推广", ParentID: &a2.ID, Level: 3, Grade: 1, Status: 1}
	db.Create(&a3)
	for _, a := range []models.Agent{a1, a2, a3} {
		db.Create(&models.AgentBalance{AgentID: a.ID})
	}
	m := models.Merchant{Name: "测试商户", CommissionMode: models.ModeAgent, Status: 1}
	db.Create(&m)

	o := testutil.PaidOrder(db, "T-AGENT-1", m.ID, a3.ID, models.ModeAgent, "1000.00")
	w := &worker.CommissionWorker{DB: db}
	if err := w.Calc(o.ID); err != nil { t.Fatal(err) }

	var ledgers []models.CommissionLedger
	db.Where("order_id = ?", o.ID).Order("level asc").Find(&ledgers)
	if len(ledgers) != 3 {
		t.Fatalf("want 3 ledgers, got %d", len(ledgers))
	}
	want := []struct{ agent uint64; tier int; amt string }{
		{a3.ID, 1, "80.00"}, {a2.ID, 2, "30.00"}, {a1.ID, 3, "10.00"},
	}
	for i, wnt := range want {
		if ledgers[i].AgentID != wnt.agent || ledgers[i].Level != wnt.tier {
			t.Fatalf("ledger[%d] agent/tier got %d/%d want %d/%d", i, ledgers[i].AgentID, ledgers[i].Level, wnt.agent, wnt.tier)
		}
		if !ledgers[i].CommissionAmount.Equal(decimal.RequireFromString(wnt.amt)) {
			t.Fatalf("ledger[%d] amount got %s want %s", i, ledgers[i].CommissionAmount, wnt.amt)
		}
	}
}

func TestLevelModeGradeCommission(t *testing.T) {
	db := testutil.OpenTestDB(t)
	testutil.SeedRules(db)
	a1 := models.Agent{Name: "总代", Level: 1, Grade: 3, Status: 1}
	db.Create(&a1)
	a2 := models.Agent{Name: "银牌直推", ParentID: &a1.ID, Level: 2, Grade: 2, Status: 1}
	db.Create(&a2)
	db.Create(&models.AgentBalance{AgentID: a1.ID})
	db.Create(&models.AgentBalance{AgentID: a2.ID})
	m := models.Merchant{Name: "等级商户", CommissionMode: models.ModeLevel, Status: 1}
	db.Create(&m)
	o := testutil.PaidOrder(db, "T-LEVEL-1", m.ID, a2.ID, models.ModeLevel, "1000.00")
	w := &worker.CommissionWorker{DB: db}
	if err := w.Calc(o.ID); err != nil { t.Fatal(err) }
	var ledgers []models.CommissionLedger
	db.Where("order_id = ?", o.ID).Find(&ledgers)
	if len(ledgers) != 1 {
		t.Fatalf("level mode should only credit direct agent, got %d", len(ledgers))
	}
	if ledgers[0].AgentID != a2.ID || ledgers[0].Level != 2 {
		t.Fatalf("want agent=%d tier=2, got %d/%d", a2.ID, ledgers[0].AgentID, ledgers[0].Level)
	}
	if !ledgers[0].CommissionAmount.Equal(decimal.RequireFromString("80.00")) {
		t.Fatalf("want 80.00 got %s", ledgers[0].CommissionAmount)
	}
}

func TestCalcIdempotent(t *testing.T) {
	db := testutil.OpenTestDB(t)
	testutil.SeedRules(db)
	a := models.Agent{Name: "独代", Level: 1, Grade: 1, Status: 1}
	db.Create(&a)
	db.Create(&models.AgentBalance{AgentID: a.ID})
	m := models.Merchant{Name: "M", CommissionMode: models.ModeAgent, Status: 1}
	db.Create(&m)
	o := testutil.PaidOrder(db, "T-IDEM-1", m.ID, a.ID, models.ModeAgent, "500.00")
	w := &worker.CommissionWorker{DB: db}
	if err := w.Calc(o.ID); err != nil { t.Fatal(err) }
	if err := w.Calc(o.ID); err != nil { t.Fatal(err) }
	var n int64
	db.Model(&models.CommissionLedger{}).Where("order_id = ?", o.ID).Count(&n)
	if n != 1 { t.Fatalf("idempotent want 1 ledger, got %d", n) }
	var bal models.AgentBalance
	db.First(&bal, a.ID)
	if !bal.Available.Equal(decimal.RequireFromString("40.00")) {
		t.Fatalf("balance should stay 40.00, got %s", bal.Available)
	}
}
