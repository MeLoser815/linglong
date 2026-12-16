package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"
	"github.com/meloser815/commission-site/internal/models"
	"github.com/meloser815/commission-site/internal/worker"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type OrderHandler struct {
	DB    *gorm.DB
	Asynq *asynq.Client
}

type createOrderReq struct {
	OrderNo        string  `json:"order_no"`
	MerchantID     uint64  `json:"merchant_id" binding:"required"`
	AgentID        *uint64 `json:"agent_id"`
	CommissionMode string  `json:"commission_mode"`
	Amount         string  `json:"amount" binding:"required"`
	PayNow         bool    `json:"pay_now"`
}

// List 订单分页列表（增强筛选，兼容旧字段）
func (h *OrderHandler) List(c *gin.Context) {
	page, size, offset := pageParams(c)
	q := h.DB.Model(&models.Order{})
	if st := c.Query("status"); st != "" {
		q = q.Where("status = ?", st)
	}
	if mode := c.Query("commission_mode"); mode != "" {
		q = q.Where("commission_mode = ?", mode)
	}
	if mid := c.Query("merchant_id"); mid != "" {
		q = q.Where("merchant_id = ?", mid)
	}
	if aid := c.Query("agent_id"); aid != "" {
		q = q.Where("agent_id = ?", aid)
	}
	if kw := strings.TrimSpace(c.Query("keyword")); kw != "" {
		q = q.Where("order_no LIKE ?", "%"+kw+"%")
	}
	if on := strings.TrimSpace(c.Query("order_no")); on != "" {
		q = q.Where("order_no LIKE ?", "%"+on+"%")
	}
	if from := c.Query("paid_from"); from != "" {
		if t, err := time.ParseInLocation("2006-01-02", from, time.Local); err == nil {
			q = q.Where("paid_at >= ?", t)
		}
	}
	if to := c.Query("paid_to"); to != "" {
		if t, err := time.ParseInLocation("2006-01-02", to, time.Local); err == nil {
			q = q.Where("paid_at < ?", t.Add(24*time.Hour))
		}
	}
	var total int64
	q.Count(&total)
	var list []models.Order
	q.Order("id desc").Offset(offset).Limit(size).Find(&list)

	mIDs, aIDs := []uint64{}, []uint64{}
	for _, o := range list {
		mIDs = append(mIDs, o.MerchantID)
		if o.AgentID != nil {
			aIDs = append(aIDs, *o.AgentID)
		}
	}
	mMap, aMap := map[uint64]string{}, map[uint64]string{}
	var merchants []models.Merchant
	var agents []models.Agent
	if len(mIDs) > 0 {
		h.DB.Select("id, name").Where("id IN ?", mIDs).Find(&merchants)
		for _, m := range merchants {
			mMap[m.ID] = m.Name
		}
	}
	if len(aIDs) > 0 {
		h.DB.Select("id, name").Where("id IN ?", aIDs).Find(&agents)
		for _, a := range agents {
			aMap[a.ID] = a.Name
		}
	}
	type row struct {
		models.Order
		MerchantName string `json:"merchant_name"`
		AgentName    string `json:"agent_name"`
	}
	out := make([]row, 0, len(list))
	for _, o := range list {
		r := row{Order: o, MerchantName: mMap[o.MerchantID]}
		if o.AgentID != nil {
			r.AgentName = aMap[*o.AgentID]
		}
		out = append(out, r)
	}
	Page(c, out, total, page, size)
}

// Detail 订单详情（含佣金流水）
func (h *OrderHandler) Detail(c *gin.Context) {
	var order models.Order
	if err := h.DB.First(&order, c.Param("id")).Error; err != nil {
		Fail(c, http.StatusNotFound, "订单不存在")
		return
	}
	var merchant models.Merchant
	h.DB.First(&merchant, order.MerchantID)
	var agentName string
	if order.AgentID != nil {
		var ag models.Agent
		if h.DB.First(&ag, *order.AgentID).Error == nil {
			agentName = ag.Name
		}
	}
	var ledgers []models.CommissionLedger
	h.DB.Where("order_id = ?", order.ID).Order("level asc, id asc").Find(&ledgers)
	aIDs := []uint64{}
	for _, l := range ledgers {
		aIDs = append(aIDs, l.AgentID)
	}
	aMap := map[uint64]string{}
	if len(aIDs) > 0 {
		var agents []models.Agent
		h.DB.Select("id, name").Where("id IN ?", aIDs).Find(&agents)
		for _, a := range agents {
			aMap[a.ID] = a.Name
		}
	}
	for i := range ledgers {
		ledgers[i].AgentName = aMap[ledgers[i].AgentID]
		ledgers[i].MerchantName = merchant.Name
	}
	OK(c, gin.H{
		"order":         order,
		"merchant_name": merchant.Name,
		"agent_name":    agentName,
		"commissions":   ledgers,
	})
}

// Create 管理员创建订单；pay_now=true 时直接标已支付并触发分佣
func (h *OrderHandler) Create(c *gin.Context) {
	var req createOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "参数不完整")
		return
	}
	amount, err := decimal.NewFromString(strings.TrimSpace(req.Amount))
	if err != nil || !amount.IsPositive() {
		Fail(c, http.StatusBadRequest, "订单金额无效")
		return
	}
	var merchant models.Merchant
	if err := h.DB.First(&merchant, req.MerchantID).Error; err != nil {
		Fail(c, http.StatusBadRequest, "商户不存在")
		return
	}
	if req.AgentID != nil {
		var ag models.Agent
		if err := h.DB.First(&ag, *req.AgentID).Error; err != nil {
			Fail(c, http.StatusBadRequest, "代理不存在")
			return
		}
	}
	mode := normalizeMode(req.CommissionMode)
	if strings.TrimSpace(req.CommissionMode) == "" {
		mode = normalizeMode(merchant.CommissionMode)
	}
	orderNo := strings.TrimSpace(req.OrderNo)
	if orderNo == "" {
		orderNo = fmt.Sprintf("ORD%s%04d", time.Now().Format("20060102150405"), time.Now().Nanosecond()%10000)
	}
	order := models.Order{
		OrderNo:        orderNo,
		MerchantID:     req.MerchantID,
		AgentID:        req.AgentID,
		CommissionMode: mode,
		Amount:         amount,
		Status:         "pending",
	}
	if req.PayNow {
		order.Status = "paid"
		now := time.Now()
		order.PaidAt = &now
	}
	if err := h.DB.Create(&order).Error; err != nil {
		Fail(c, http.StatusInternalServerError, "创建订单失败（订单号可能重复）")
		return
	}
	WriteOpLog(h.DB, c, "order", "create", order.OrderNo, "创建订单")
	if order.Status == "paid" {
		WriteOpLog(h.DB, c, "order", "pay", order.OrderNo, "创建并支付订单")
		h.triggerCalc(order.ID)
	}
	OK(c, order)
}

// Pay 标记订单已支付并触发分佣计算
func (h *OrderHandler) Pay(c *gin.Context) {
	var order models.Order
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(forUpdate()).First(&order, c.Param("id")).Error; err != nil {
			return err
		}
		if order.Status == "paid" {
			return nil
		}
		if order.Status != "pending" {
			return fmt.Errorf("订单状态不可支付: %s", order.Status)
		}
		order.Status = "paid"
		now := time.Now()
		order.PaidAt = &now
		return tx.Save(&order).Error
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, http.StatusNotFound, "订单不存在")
			return
		}
		Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	WriteOpLog(h.DB, c, "order", "pay", order.OrderNo, "订单支付")
	h.triggerCalc(order.ID)
	var ledgers []models.CommissionLedger
	h.DB.Where("order_id = ?", order.ID).Find(&ledgers)
	OK(c, gin.H{
		"order":       order,
		"commissions": ledgers,
	})
}

func (h *OrderHandler) triggerCalc(orderID uint64) {
	if h.Asynq != nil {
		_ = worker.EnqueueCalc(h.Asynq, orderID)
	}
	w := &worker.CommissionWorker{DB: h.DB}
	_ = w.Calc(orderID)
}
