package handlers

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/meloser815/commission-site/internal/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type DashboardHandler struct {
	DB *gorm.DB
}

func (h *DashboardHandler) Stats(c *gin.Context) {
	var orderCount int64
	var merchantCount int64
	var agentCount int64
	var commissionSum decimal.Decimal
	var orderSum decimal.Decimal

	h.DB.Model(&models.Order{}).Where("status = ?", "paid").Count(&orderCount)
	h.DB.Model(&models.Merchant{}).Where("status = 1").Count(&merchantCount)
	h.DB.Model(&models.Agent{}).Where("status = 1").Count(&agentCount)

	type sumRow struct{ Total decimal.Decimal }
	var cs, os sumRow
	h.DB.Model(&models.CommissionLedger{}).Select("COALESCE(SUM(commission_amount),0) as total").Scan(&cs)
	h.DB.Model(&models.Order{}).Where("status = ?", "paid").Select("COALESCE(SUM(amount),0) as total").Scan(&os)
	commissionSum = cs.Total
	orderSum = os.Total

	// 近 7 日趋势
	type dayPoint struct {
		Day   string          `json:"day"`
		Order decimal.Decimal `json:"order_amount"`
		Comm  decimal.Decimal `json:"commission_amount"`
	}
	trend := make([]dayPoint, 0, 7)
	now := time.Now()
	for i := 6; i >= 0; i-- {
		d := now.AddDate(0, 0, -i)
		start := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, d.Location())
		end := start.Add(24 * time.Hour)
		var o, cm sumRow
		h.DB.Model(&models.Order{}).Where("status = ? AND paid_at >= ? AND paid_at < ?", "paid", start, end).
			Select("COALESCE(SUM(amount),0) as total").Scan(&o)
		h.DB.Model(&models.CommissionLedger{}).Where("created_at >= ? AND created_at < ?", start, end).
			Select("COALESCE(SUM(commission_amount),0) as total").Scan(&cm)
		trend = append(trend, dayPoint{Day: start.Format("01-02"), Order: o.Total, Comm: cm.Total})
	}

	// 分佣占比按层级
	type shareRow struct {
		Level int             `json:"level"`
		Total decimal.Decimal `json:"amount"`
	}
	var shares []shareRow
	h.DB.Model(&models.CommissionLedger{}).
		Select("level, COALESCE(SUM(commission_amount),0) as total").
		Group("level").Order("level").Scan(&shares)

	OK(c, gin.H{
		"order_count":       orderCount,
		"merchant_count":    merchantCount,
		"agent_count":       agentCount,
		"order_amount":      orderSum,
		"commission_amount": commissionSum,
		"trend":             trend,
		"share_by_level":    shares,
		"demo":              true,
	})
}
