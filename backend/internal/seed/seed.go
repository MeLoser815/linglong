package seed

import (
	"fmt"
	"log"
	"time"

	"github.com/hibiken/asynq"
	"github.com/meloser815/commission-site/internal/auth"
	"github.com/meloser815/commission-site/internal/models"
	"github.com/meloser815/commission-site/internal/worker"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

func Run(db *gorm.DB, client *asynq.Client) error {
	var count int64
	db.Model(&models.User{}).Count(&count)
	if count > 0 {
		log.Println("seed skipped: data exists")
		return nil
	}
	log.Println("seeding demo data...")

	hash, _ := auth.HashPassword("admin123")
	admin := models.User{Username: "admin", PasswordHash: hash, DisplayName: "平台管理员", Role: "admin", Status: 1}
	if err := db.Create(&admin).Error; err != nil {
		return err
	}

	merchants := []models.Merchant{
		{Name: "星云咖啡旗舰店", ContactName: "陈经理", ContactPhone: "13800001111", Status: 1},
		{Name: "青禾生鲜超市", ContactName: "李店长", ContactPhone: "13800002222", Status: 1},
		{Name: "澜廷酒店直营", ContactName: "王总监", ContactPhone: "13800003333", Status: 1},
		{Name: "极光数码专营", ContactName: "赵主管", ContactPhone: "13800004444", Status: 1},
		{Name: "暖阳母婴馆", ContactName: "周店长", ContactPhone: "13800005555", Status: 1},
	}
	if err := db.Create(&merchants).Error; err != nil {
		return err
	}

	rules := []models.CommissionRule{
		{Name: "一级代理佣金", Level: 1, Rate: decimal.RequireFromString("0.080000"), Description: "直推代理：订单金额 8%", Status: 1},
		{Name: "二级代理佣金", Level: 2, Rate: decimal.RequireFromString("0.030000"), Description: "上级代理：订单金额 3%", Status: 1},
		{Name: "三级代理佣金", Level: 3, Rate: decimal.RequireFromString("0.010000"), Description: "再上级代理：订单金额 1%", Status: 1},
	}
	if err := db.Create(&rules).Error; err != nil {
		return err
	}

	// 三级代理树
	a1 := models.Agent{Name: "华东总代·林远", Level: 1, Path: "", Status: 1}
	if err := db.Create(&a1).Error; err != nil {
		return err
	}
	a1.Path = fmt.Sprintf("/%d", a1.ID)
	db.Save(&a1)

	a2 := models.Agent{Name: "上海区域·苏晴", ParentID: &a1.ID, Level: 2, Status: 1}
	if err := db.Create(&a2).Error; err != nil {
		return err
	}
	a2.Path = fmt.Sprintf("%s/%d", a1.Path, a2.ID)
	db.Save(&a2)

	a3 := models.Agent{Name: "浦东推广·韩磊", ParentID: &a2.ID, Level: 3, Status: 1}
	a4 := models.Agent{Name: "静安推广·程薇", ParentID: &a2.ID, Level: 3, Status: 1}
	if err := db.Create(&a3).Error; err != nil {
		return err
	}
	if err := db.Create(&a4).Error; err != nil {
		return err
	}
	a3.Path = fmt.Sprintf("%s/%d", a2.Path, a3.ID)
	a4.Path = fmt.Sprintf("%s/%d", a2.Path, a4.ID)
	db.Save(&a3)
	db.Save(&a4)

	a5 := models.Agent{Name: "华北总代·白羽", Level: 1, Status: 1}
	db.Create(&a5)
	a5.Path = fmt.Sprintf("/%d", a5.ID)
	db.Save(&a5)
	a6 := models.Agent{Name: "北京区域·陆宁", ParentID: &a5.ID, Level: 2, Status: 1}
	db.Create(&a6)
	a6.Path = fmt.Sprintf("%s/%d", a5.Path, a6.ID)
	db.Save(&a6)

	for _, a := range []models.Agent{a1, a2, a3, a4, a5, a6} {
		db.Create(&models.AgentBalance{AgentID: a.ID, Available: decimal.Zero, Frozen: decimal.Zero, TotalEarned: decimal.Zero})
	}

	now := time.Now()
	type od struct {
		No     string
		Mid    uint64
		Aid    uint64
		Amount string
		DaysAgo int
	}
	orders := []od{
		{"DEMO20261216001", merchants[0].ID, a3.ID, "1280.00", 0},
		{"DEMO20261216002", merchants[1].ID, a3.ID, "560.50", 0},
		{"DEMO20261215001", merchants[0].ID, a4.ID, "2399.00", 1},
		{"DEMO20261215002", merchants[2].ID, a6.ID, "8800.00", 1},
		{"DEMO20261214001", merchants[3].ID, a3.ID, "4599.00", 2},
		{"DEMO20261214002", merchants[4].ID, a4.ID, "699.00", 2},
		{"DEMO20261213001", merchants[1].ID, a6.ID, "1520.00", 3},
		{"DEMO20261213002", merchants[2].ID, a3.ID, "3200.00", 3},
		{"DEMO20261212001", merchants[0].ID, a4.ID, "980.00", 4},
		{"DEMO20261212002", merchants[3].ID, a6.ID, "6700.00", 4},
		{"DEMO20261211001", merchants[4].ID, a3.ID, "430.00", 5},
		{"DEMO20261210001", merchants[1].ID, a4.ID, "2100.00", 6},
		{"DEMO20261209001", merchants[2].ID, a3.ID, "5400.00", 7},
		{"ORDPENDING001", merchants[0].ID, a3.ID, "199.00", 0},
	}

	var paidIDs []uint64
	for i, o := range orders {
		paidAt := now.AddDate(0, 0, -o.DaysAgo).Add(-time.Duration(i) * time.Hour)
		aid := o.Aid
		status := "paid"
		var paidPtr *time.Time
		if o.No == "ORDPENDING001" {
			status = "pending"
			paidPtr = nil
		} else {
			paidPtr = &paidAt
		}
		row := models.Order{
			OrderNo:    o.No,
			MerchantID: o.Mid,
			AgentID:    &aid,
			Amount:     decimal.RequireFromString(o.Amount),
			Status:     status,
			PaidAt:     paidPtr,
		}
		if err := db.Create(&row).Error; err != nil {
			return err
		}
		if status == "paid" {
			paidIDs = append(paidIDs, row.ID)
		}
	}

	// 异步计算佣金；同时同步跑一次保证演示数据立刻可见
	w := &worker.CommissionWorker{DB: db}
	for _, id := range paidIDs {
		if err := w.Calc(id); err != nil {
			log.Printf("calc order %d: %v", id, err)
		}
	}
	_ = client // 保留参数，运行时可继续入队新订单

	// 结算单演示
	settlements := []models.Settlement{
		{
			SettlementNo: "ST20261130001",
			AgentID:      a3.ID,
			Amount:       decimal.RequireFromString("1860.40"),
			PeriodStart:  time.Date(2026, 11, 1, 0, 0, 0, 0, time.Local),
			PeriodEnd:    time.Date(2026, 11, 30, 0, 0, 0, 0, time.Local),
			Status:       "paid",
			PaidAt:       ptrTime(time.Date(2026, 12, 3, 10, 0, 0, 0, time.Local)),
		},
		{
			SettlementNo: "ST20261215001",
			AgentID:      a2.ID,
			Amount:       decimal.RequireFromString("920.15"),
			PeriodStart:  time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local),
			PeriodEnd:    time.Date(2026, 12, 15, 0, 0, 0, 0, time.Local),
			Status:       "processing",
		},
		{
			SettlementNo: "ST20261215002",
			AgentID:      a6.ID,
			Amount:       decimal.RequireFromString("1361.60"),
			PeriodStart:  time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local),
			PeriodEnd:    time.Date(2026, 12, 15, 0, 0, 0, 0, time.Local),
			Status:       "pending",
		},
	}
	if err := db.Create(&settlements).Error; err != nil {
		return err
	}

	log.Println("seed done: admin / admin123")
	return nil
}

func ptrTime(t time.Time) *time.Time { return &t }

