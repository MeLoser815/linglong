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
	if count == 0 {
		if err := fullSeed(db, client); err != nil {
			return err
		}
	} else {
		log.Println("seed skipped core: data exists")
	}
	return ensureExtras(db)
}

func fullSeed(db *gorm.DB, client *asynq.Client) error {
	log.Println("seeding demo data...")

	hash, _ := auth.HashPassword("admin123")
	admin := models.User{Username: "admin", PasswordHash: hash, DisplayName: "平台管理员", Role: "admin", Status: 1}
	if err := db.Create(&admin).Error; err != nil {
		return err
	}

	merchants := []models.Merchant{
		{Name: "星云咖啡旗舰店", ContactName: "陈经理", ContactPhone: "13800001111", CommissionMode: models.ModeAgent, Status: 1},
		{Name: "青禾生鲜超市", ContactName: "李店长", ContactPhone: "13800002222", CommissionMode: models.ModeAgent, Status: 1},
		{Name: "澜廷酒店直营", ContactName: "王总监", ContactPhone: "13800003333", CommissionMode: models.ModeLevel, Status: 1},
		{Name: "极光数码专营", ContactName: "赵主管", ContactPhone: "13800004444", CommissionMode: models.ModeLevel, Status: 1},
		{Name: "暖阳母婴馆", ContactName: "周店长", ContactPhone: "13800005555", CommissionMode: models.ModeAgent, Status: 1},
	}
	if err := db.Create(&merchants).Error; err != nil {
		return err
	}

	rules := []models.CommissionRule{
		{Name: "一级代理佣金", Mode: models.ModeAgent, Level: 1, Rate: decimal.RequireFromString("0.080000"), Description: "代理模式直推：订单金额 × 0.08", Status: 1},
		{Name: "二级代理佣金", Mode: models.ModeAgent, Level: 2, Rate: decimal.RequireFromString("0.030000"), Description: "代理模式上级：订单金额 × 0.03", Status: 1},
		{Name: "三级代理佣金", Mode: models.ModeAgent, Level: 3, Rate: decimal.RequireFromString("0.010000"), Description: "代理模式再上级：订单金额 × 0.01", Status: 1},
		{Name: "普通代理佣金", Mode: models.ModeLevel, Level: 1, Rate: decimal.RequireFromString("0.050000"), Description: "等级模式：普通代理 0.05", Status: 1},
		{Name: "银牌代理佣金", Mode: models.ModeLevel, Level: 2, Rate: decimal.RequireFromString("0.080000"), Description: "等级模式：银牌代理 0.08", Status: 1},
		{Name: "金牌代理佣金", Mode: models.ModeLevel, Level: 3, Rate: decimal.RequireFromString("0.120000"), Description: "等级模式：金牌代理 0.12", Status: 1},
	}
	if err := db.Create(&rules).Error; err != nil {
		return err
	}

	a1 := models.Agent{Name: "华东总代·林远", Level: 1, Grade: 3, Rate: decimal.RequireFromString("0.120000"), Path: "", Status: 1}
	if err := db.Create(&a1).Error; err != nil {
		return err
	}
	a1.Path = fmt.Sprintf("/%d", a1.ID)
	db.Save(&a1)

	a2 := models.Agent{Name: "上海区域·苏晴", ParentID: &a1.ID, Level: 2, Grade: 2, Rate: decimal.RequireFromString("0.080000"), Status: 1}
	if err := db.Create(&a2).Error; err != nil {
		return err
	}
	a2.Path = fmt.Sprintf("%s/%d", a1.Path, a2.ID)
	db.Save(&a2)

	a3 := models.Agent{Name: "浦东推广·韩磊", ParentID: &a2.ID, Level: 3, Grade: 1, Rate: decimal.RequireFromString("0.050000"), Status: 1}
	a4 := models.Agent{Name: "静安推广·程薇", ParentID: &a2.ID, Level: 3, Grade: 2, Rate: decimal.RequireFromString("0.080000"), Status: 1}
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

	a5 := models.Agent{Name: "华北总代·白羽", Level: 1, Grade: 3, Rate: decimal.RequireFromString("0.120000"), Status: 1}
	db.Create(&a5)
	a5.Path = fmt.Sprintf("/%d", a5.ID)
	db.Save(&a5)
	a6 := models.Agent{Name: "北京区域·陆宁", ParentID: &a5.ID, Level: 2, Grade: 2, Rate: decimal.RequireFromString("0.080000"), Status: 1}
	db.Create(&a6)
	a6.Path = fmt.Sprintf("%s/%d", a5.Path, a6.ID)
	db.Save(&a6)

	for _, a := range []models.Agent{a1, a2, a3, a4, a5, a6} {
		db.Create(&models.AgentBalance{AgentID: a.ID, Available: decimal.Zero, Frozen: decimal.Zero, TotalEarned: decimal.Zero})
	}

	// 绑定部分商户的推荐代理
	merchants[0].ReferrerAgentID = &a3.ID
	merchants[2].ReferrerAgentID = &a6.ID
	db.Save(&merchants[0])
	db.Save(&merchants[2])

	now := time.Now()
	type od struct {
		No      string
		Mid     uint64
		Aid     uint64
		Amount  string
		DaysAgo int
		Mode    string
	}
	orders := []od{
		{"DEMO20261216001", merchants[0].ID, a3.ID, "1280.00", 0, models.ModeAgent},
		{"DEMO20261216002", merchants[1].ID, a3.ID, "560.50", 0, models.ModeAgent},
		{"DEMO20261215001", merchants[0].ID, a4.ID, "2399.00", 1, models.ModeAgent},
		{"DEMO20261215002", merchants[2].ID, a6.ID, "8800.00", 1, models.ModeLevel},
		{"DEMO20261214001", merchants[3].ID, a3.ID, "4599.00", 2, models.ModeLevel},
		{"DEMO20261214002", merchants[4].ID, a4.ID, "699.00", 2, models.ModeAgent},
		{"DEMO20261213001", merchants[1].ID, a6.ID, "1520.00", 3, models.ModeAgent},
		{"DEMO20261213002", merchants[2].ID, a3.ID, "3200.00", 3, models.ModeLevel},
		{"DEMO20261212001", merchants[0].ID, a4.ID, "980.00", 4, models.ModeAgent},
		{"DEMO20261212002", merchants[3].ID, a6.ID, "6700.00", 4, models.ModeLevel},
		{"DEMO20261211001", merchants[4].ID, a3.ID, "430.00", 5, models.ModeAgent},
		{"DEMO20261210001", merchants[1].ID, a4.ID, "2100.00", 6, models.ModeAgent},
		{"DEMO20261209001", merchants[2].ID, a3.ID, "5400.00", 7, models.ModeLevel},
		{"ORDPENDING001", merchants[0].ID, a3.ID, "199.00", 0, models.ModeAgent},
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
			OrderNo:        o.No,
			MerchantID:     o.Mid,
			AgentID:        &aid,
			CommissionMode: o.Mode,
			Amount:         decimal.RequireFromString(o.Amount),
			Status:         status,
			PaidAt:         paidPtr,
		}
		if err := db.Create(&row).Error; err != nil {
			return err
		}
		if status == "paid" {
			paidIDs = append(paidIDs, row.ID)
		}
	}

	w := &worker.CommissionWorker{DB: db}
	for _, id := range paidIDs {
		if err := w.Calc(id); err != nil {
			log.Printf("calc order %d: %v", id, err)
		}
	}
	_ = client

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

// ensureExtras 在已有库上补齐等级规则、代理 grade、入驻申请与模式演示订单
func ensureExtras(db *gorm.DB) error {
	// 代理模式规则补 mode 字段已由 migration 默认 agent；确保等级规则存在
	ensureLevelRule(db, 1, "普通代理佣金", "0.050000", "等级模式：普通代理 0.05")
	ensureLevelRule(db, 2, "银牌代理佣金", "0.080000", "等级模式：银牌代理 0.08")
	ensureLevelRule(db, 3, "金牌代理佣金", "0.120000", "等级模式：金牌代理 0.12")

	// 为代理补 grade（按树深度粗略映射，仅在仍为默认 1 且 level>1 时调整展示用）
	var agents []models.Agent
	db.Find(&agents)
	for _, a := range agents {
		if a.Grade != 1 {
			continue
		}
		grade := 1
		switch a.Level {
		case 1:
			grade = 3
		case 2:
			grade = 2
		default:
			grade = 1
		}
		// 静安推广演示银牌
		if a.Name == "静安推广·程薇" {
			grade = 2
		}
		db.Model(&a).Update("grade", grade)
	}

	// 部分商户改为等级模式（按名称）
	db.Model(&models.Merchant{}).Where("name IN ?", []string{"澜廷酒店直营", "极光数码专营"}).
		Update("commission_mode", models.ModeLevel)

	var appCount int64
	db.Model(&models.MerchantApplication{}).Count(&appCount)
	if appCount == 0 {
		var a3 models.Agent
		db.Where("name LIKE ?", "%韩磊%").First(&a3)
		var ref *uint64
		if a3.ID > 0 {
			id := a3.ID
			ref = &id
		}
		now := time.Now()
		apps := []models.MerchantApplication{
			{Name: "云栖茶馆", ContactName: "刘芳", ContactPhone: "13900001001", ReferrerAgentID: ref, CommissionMode: models.ModeAgent, Status: "pending", Remark: "希望走代理分佣"},
			{Name: "北岛健身", ContactName: "高峰", ContactPhone: "13900001002", CommissionMode: models.ModeLevel, Status: "pending"},
			{Name: "拾光书店", ContactName: "沈悦", ContactPhone: "13900001003", ReferrerAgentID: ref, CommissionMode: models.ModeAgent, Status: "approved", ReviewerID: ptrUint(1), ReviewedAt: &now, MerchantID: nil},
			{Name: "违规烧烤摊", ContactName: "无名", ContactPhone: "13900001999", CommissionMode: models.ModeAgent, Status: "rejected", RejectReason: "资质不全", ReviewerID: ptrUint(1), ReviewedAt: &now},
		}
		// approved 申请补正式商户
		for i := range apps {
			if apps[i].Status == "approved" {
				m := models.Merchant{
					Name: apps[i].Name, ContactName: apps[i].ContactName, ContactPhone: apps[i].ContactPhone,
					CommissionMode: apps[i].CommissionMode, ReferrerAgentID: apps[i].ReferrerAgentID, Status: 1,
				}
				if err := db.Create(&m).Error; err != nil {
					return err
				}
				apps[i].MerchantID = &m.ID
			}
		}
		if err := db.Create(&apps).Error; err != nil {
			return err
		}
		log.Println("seed extras: merchant applications")
	}

	// 若还没有等级模式已支付订单，补一笔并计算
	var levelPaid int64
	db.Model(&models.Order{}).Where("commission_mode = ? AND status = ?", models.ModeLevel, "paid").Count(&levelPaid)
	if levelPaid == 0 {
		var m models.Merchant
		db.Where("commission_mode = ?", models.ModeLevel).First(&m)
		var ag models.Agent
		db.Order("id asc").First(&ag)
		if m.ID > 0 && ag.ID > 0 {
			aid := ag.ID
			now := time.Now()
			o := models.Order{
				OrderNo: "DEMOLEVEL001", MerchantID: m.ID, AgentID: &aid,
				CommissionMode: models.ModeLevel, Amount: decimal.RequireFromString("1000.00"),
				Status: "paid", PaidAt: &now,
			}
			if err := db.Create(&o).Error; err == nil {
				w := &worker.CommissionWorker{DB: db}
				_ = w.Calc(o.ID)
				log.Println("seed extras: level-mode demo order")
			}
		}
	}


	if err := ensureAgentAccountsAndRates(db); err != nil {
		return err
	}
	if err := ensureSettingsAndProducts(db); err != nil {
		return err
	}

	var logCount int64
	db.Model(&models.OperationLog{}).Count(&logCount)
	if logCount == 0 {
		now := time.Now()
		logs := []models.OperationLog{
			{OperatorID: 1, OperatorName: "平台管理员", Module: "auth", Action: "login", Target: "admin", Detail: "登录成功", IP: "127.0.0.1", CreatedAt: now.Add(-48 * time.Hour)},
			{OperatorID: 1, OperatorName: "平台管理员", Module: "application", Action: "approve", Target: "拾光书店", Detail: "入驻申请通过", IP: "127.0.0.1", CreatedAt: now.Add(-36 * time.Hour)},
			{OperatorID: 1, OperatorName: "平台管理员", Module: "application", Action: "reject", Target: "违规烧烤摊", Detail: "入驻申请拒绝: 资质不全", IP: "127.0.0.1", CreatedAt: now.Add(-30 * time.Hour)},
			{OperatorID: 1, OperatorName: "平台管理员", Module: "rules", Action: "update", Target: "一级代理佣金", Detail: "更新分佣规则", IP: "127.0.0.1", CreatedAt: now.Add(-24 * time.Hour)},
			{OperatorID: 1, OperatorName: "平台管理员", Module: "agent", Action: "create", Target: "华北总代·白羽", Detail: "种子演示代理创建记录", IP: "127.0.0.1", CreatedAt: now.Add(-20 * time.Hour)},
			{OperatorID: 1, OperatorName: "平台管理员", Module: "order", Action: "pay", Target: "DEMOLEVEL001", Detail: "订单支付", IP: "127.0.0.1", CreatedAt: now.Add(-12 * time.Hour)},
			{OperatorID: 1, OperatorName: "平台管理员", Module: "profile", Action: "update", Target: "admin", Detail: "显示名演示调整（已还原）", IP: "127.0.0.1", CreatedAt: now.Add(-6 * time.Hour)},
			{OperatorID: 1, OperatorName: "平台管理员", Module: "agent_migrate", Action: "migrate", Target: "演示迁移记录", Detail: "种子演示占位日志", IP: "127.0.0.1", CreatedAt: now.Add(-2 * time.Hour)},
		}
		if err := db.Create(&logs).Error; err != nil {
			return err
		}
		log.Println("seed extras: operation logs")
	}

	return nil
}


func ensureAgentAccountsAndRates(db *gorm.DB) error {
	var agents []models.Agent
	if err := db.Order("id asc").Find(&agents).Error; err != nil {
		return err
	}
	for _, a := range agents {
		// 费率：若仍为 0，按等级默认初始化
		if a.Rate.IsZero() {
			rate := decimal.RequireFromString("0.050000")
			switch a.Grade {
			case 2:
				rate = decimal.RequireFromString("0.080000")
			case 3:
				rate = decimal.RequireFromString("0.120000")
			}
			db.Model(&a).Update("rate", rate)
			a.Rate = rate
		}
		if a.UserID != nil {
			continue
		}
		username := fmt.Sprintf("agent%02d", a.ID)
		var n int64
		db.Model(&models.User{}).Where("username = ?", username).Count(&n)
		if n > 0 {
			username = fmt.Sprintf("agent%d", a.ID)
		}
		hash, err := auth.HashPassword("agent123")
		if err != nil {
			return err
		}
		u := models.User{
			Username: username, PasswordHash: hash, DisplayName: a.Name,
			Role: "agent", Status: 1,
		}
		if err := db.Create(&u).Error; err != nil {
			return err
		}
		if err := db.Model(&models.Agent{}).Where("id = ?", a.ID).Update("user_id", u.ID).Error; err != nil {
			return err
		}
		log.Printf("seed extras: agent account %s -> #%d %s", username, a.ID, a.Name)
	}
	return nil
}

func ensureSettingsAndProducts(db *gorm.DB) error {
	ensureSetting(db, models.SettingGlobalMarkupRate, "0.300000", "供货商统一加价率，默认 0.3（即 30%）")
	ensureSetting(db, models.SettingPlatformDefaultAgentRate, "0.200000", "平台管理员直属下级代理默认费率")

	var productCount int64
	db.Model(&models.Product{}).Count(&productCount)
	if productCount > 0 {
		return nil
	}
	var merchants []models.Merchant
	db.Order("id asc").Limit(3).Find(&merchants)
	if len(merchants) == 0 {
		return nil
	}
	// 给第一家设单独加价 0.25，其余跟随统一 0.3
	m25 := decimal.RequireFromString("0.250000")
	db.Model(&merchants[0]).Update("markup_rate", m25)

	samples := []struct {
		mid   uint64
		name  string
		cost  string
		spec  *string
	}{
		{merchants[0].ID, "精品美式咖啡豆 454g", "100.00", nil},
		{merchants[0].ID, "限定礼盒套装", "200.00", strPtr("288.00")},
	}
	if len(merchants) > 1 {
		samples = append(samples,
			struct {
				mid  uint64
				name string
				cost string
				spec *string
			}{merchants[1].ID, "有机生菜 500g", "12.00", nil},
			struct {
				mid  uint64
				name string
				cost string
				spec *string
			}{merchants[1].ID, "时令果篮", "68.00", strPtr("88.00")},
		)
	}
	for _, s := range samples {
		p := models.Product{
			MerchantID: s.mid, Name: s.name,
			CostPrice: decimal.RequireFromString(s.cost), Status: 1,
		}
		if s.spec != nil {
			v := decimal.RequireFromString(*s.spec)
			p.SpecifiedPrice = &v
		}
		if err := db.Create(&p).Error; err != nil {
			return err
		}
	}
	log.Println("seed extras: settings + demo products")
	return nil
}

func ensureSetting(db *gorm.DB, key, value, desc string) {
	var n int64
	db.Model(&models.SystemSetting{}).Where("setting_key = ?", key).Count(&n)
	if n > 0 {
		return
	}
	_ = db.Create(&models.SystemSetting{SettingKey: key, SettingValue: value, Description: desc}).Error
}

func strPtr(s string) *string { return &s }

func ensureLevelRule(db *gorm.DB, level int, name, rate, desc string) {
	var n int64
	db.Model(&models.CommissionRule{}).Where("mode = ? AND level = ?", models.ModeLevel, level).Count(&n)
	if n > 0 {
		return
	}
	_ = db.Create(&models.CommissionRule{
		Name: name, Mode: models.ModeLevel, Level: level,
		Rate: decimal.RequireFromString(rate), Description: desc, Status: 1,
	}).Error
}

func ptrTime(t time.Time) *time.Time { return &t }
func ptrUint(v uint64) *uint64     { return &v }
