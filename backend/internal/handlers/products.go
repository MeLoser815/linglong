package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/meloser815/commission-site/internal/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type ProductHandler struct {
	DB *gorm.DB
}

func (h *ProductHandler) attachPrices(list []models.Product, merchant *models.Merchant) {
	global := GetGlobalMarkupRate(h.DB)
	var mMarkup *decimal.Decimal
	if merchant != nil {
		mMarkup = merchant.MarkupRate
	}
	for i := range list {
		sell, src, eff := ComputeSellPrice(list[i].CostPrice, list[i].SpecifiedPrice, mMarkup, global)
		list[i].SellPrice = sell
		list[i].PriceSource = src
		list[i].EffectiveMarkup = eff
		if merchant != nil {
			list[i].MerchantName = merchant.Name
		}
	}
}

func (h *ProductHandler) List(c *gin.Context) {
	mid, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, http.StatusBadRequest, "供货商 ID 无效")
		return
	}
	var merchant models.Merchant
	if err := h.DB.First(&merchant, mid).Error; err != nil {
		Fail(c, http.StatusNotFound, "供货商不存在")
		return
	}
	page, size, offset := pageParams(c)
	q := h.DB.Model(&models.Product{}).Where("merchant_id = ?", mid)
	if kw := strings.TrimSpace(c.Query("keyword")); kw != "" {
		q = q.Where("name LIKE ?", "%"+kw+"%")
	}
	var total int64
	q.Count(&total)
	var list []models.Product
	q.Order("id desc").Offset(offset).Limit(size).Find(&list)
	h.attachPrices(list, &merchant)
	Page(c, list, total, page, size)
}

type productCreateReq struct {
	Name           string  `json:"name" binding:"required"`
	CostPrice      string  `json:"cost_price" binding:"required"`
	SpecifiedPrice *string `json:"specified_price"`
	Status         *int8   `json:"status"`
}

func parseMoney(text string, allowEmpty bool) (*decimal.Decimal, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		if allowEmpty {
			return nil, nil
		}
		return nil, fmt.Errorf("金额不能为空")
	}
	v, err := decimal.NewFromString(text)
	if err != nil {
		return nil, fmt.Errorf("金额格式不正确")
	}
	if v.IsNegative() {
		return nil, fmt.Errorf("金额不能为负数")
	}
	return &v, nil
}

func (h *ProductHandler) Create(c *gin.Context) {
	mid, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, http.StatusBadRequest, "供货商 ID 无效")
		return
	}
	var merchant models.Merchant
	if err := h.DB.First(&merchant, mid).Error; err != nil {
		Fail(c, http.StatusNotFound, "供货商不存在")
		return
	}
	var req productCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "请填写商品名称和供货价")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > 64 {
		Fail(c, http.StatusBadRequest, "商品名称无效")
		return
	}
	cost, err := parseMoney(req.CostPrice, false)
	if err != nil {
		Fail(c, http.StatusBadRequest, "供货价"+err.Error())
		return
	}
	var specified *decimal.Decimal
	if req.SpecifiedPrice != nil {
		specified, err = parseMoney(*req.SpecifiedPrice, true)
		if err != nil {
			Fail(c, http.StatusBadRequest, "指定售价"+err.Error())
			return
		}
	}
	status := int8(1)
	if req.Status != nil {
		status = *req.Status
	}
	p := models.Product{
		MerchantID: mid, Name: name, CostPrice: *cost,
		SpecifiedPrice: specified, Status: status,
	}
	if err := h.DB.Create(&p).Error; err != nil {
		Fail(c, http.StatusInternalServerError, "创建商品失败")
		return
	}
	h.attachPrices([]models.Product{p}, &merchant)
	detail := fmt.Sprintf("供货价=%s", cost.StringFixed(2))
	if specified != nil {
		detail += "；指定售价=" + specified.StringFixed(2)
	}
	WriteOpLog(h.DB, c, "product", "create", fmt.Sprintf("#%d %s", p.ID, p.Name), detail)
	list := []models.Product{p}
	h.attachPrices(list, &merchant)
	OK(c, list[0])
}

type productUpdateReq struct {
	Name            string  `json:"name" binding:"required"`
	CostPrice       string  `json:"cost_price" binding:"required"`
	SpecifiedPrice  *string `json:"specified_price"`
	ClearSpecified  bool    `json:"clear_specified"`
	Status          *int8   `json:"status"`
}

func (h *ProductHandler) Update(c *gin.Context) {
	mid, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	pid, _ := strconv.ParseUint(c.Param("productId"), 10, 64)
	var merchant models.Merchant
	if err := h.DB.First(&merchant, mid).Error; err != nil {
		Fail(c, http.StatusNotFound, "供货商不存在")
		return
	}
	var p models.Product
	if err := h.DB.Where("id = ? AND merchant_id = ?", pid, mid).First(&p).Error; err != nil {
		Fail(c, http.StatusNotFound, "商品不存在")
		return
	}
	var req productUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "请填写商品名称和供货价")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > 64 {
		Fail(c, http.StatusBadRequest, "商品名称无效")
		return
	}
	cost, err := parseMoney(req.CostPrice, false)
	if err != nil {
		Fail(c, http.StatusBadRequest, "供货价"+err.Error())
		return
	}
	updates := map[string]interface{}{
		"name":       name,
		"cost_price": *cost,
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if req.ClearSpecified {
		updates["specified_price"] = nil
	} else if req.SpecifiedPrice != nil {
		specified, err := parseMoney(*req.SpecifiedPrice, true)
		if err != nil {
			Fail(c, http.StatusBadRequest, "指定售价"+err.Error())
			return
		}
		if specified == nil {
			updates["specified_price"] = nil
		} else {
			updates["specified_price"] = *specified
		}
	}
	if err := h.DB.Model(&p).Updates(updates).Error; err != nil {
		Fail(c, http.StatusInternalServerError, "更新商品失败")
		return
	}
	h.DB.First(&p, pid)
	list := []models.Product{p}
	h.attachPrices(list, &merchant)
	WriteOpLog(h.DB, c, "product", "update", fmt.Sprintf("#%d %s", p.ID, p.Name), "更新商品/指定售价")
	OK(c, list[0])
}

func (h *ProductHandler) Delete(c *gin.Context) {
	mid, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	pid, _ := strconv.ParseUint(c.Param("productId"), 10, 64)
	var p models.Product
	if err := h.DB.Where("id = ? AND merchant_id = ?", pid, mid).First(&p).Error; err != nil {
		Fail(c, http.StatusNotFound, "商品不存在")
		return
	}
	if err := h.DB.Delete(&p).Error; err != nil {
		Fail(c, http.StatusInternalServerError, "删除失败")
		return
	}
	WriteOpLog(h.DB, c, "product", "delete", fmt.Sprintf("#%d %s", p.ID, p.Name), "删除商品")
	OK(c, gin.H{"ok": true})
}

// PreviewPrice 试算售价（不落库）
func (h *ProductHandler) PreviewPrice(c *gin.Context) {
	mid, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var merchant models.Merchant
	if err := h.DB.First(&merchant, mid).Error; err != nil {
		Fail(c, http.StatusNotFound, "供货商不存在")
		return
	}
	var body struct {
		CostPrice      string  `json:"cost_price"`
		SpecifiedPrice *string `json:"specified_price"`
	}
	_ = c.ShouldBindJSON(&body)
	cost, err := parseMoney(body.CostPrice, false)
	if err != nil {
		Fail(c, http.StatusBadRequest, "供货价"+err.Error())
		return
	}
	var specified *decimal.Decimal
	if body.SpecifiedPrice != nil {
		specified, err = parseMoney(*body.SpecifiedPrice, true)
		if err != nil {
			Fail(c, http.StatusBadRequest, "指定售价"+err.Error())
			return
		}
	}
	global := GetGlobalMarkupRate(h.DB)
	sell, src, eff := ComputeSellPrice(*cost, specified, merchant.MarkupRate, global)
	OK(c, gin.H{
		"sell_price":       sell.StringFixed(2),
		"price_source":     src,
		"effective_markup": formatRatePercent(eff),
		"global_markup":    formatRatePercent(global),
	})
}
