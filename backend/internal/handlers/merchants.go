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

type MerchantHandler struct {
	DB *gorm.DB
}

type merchantRow struct {
	models.Merchant
	EffectiveMarkup string `json:"effective_markup"`
	MarkupSource    string `json:"markup_source"` // merchant_markup | global_markup
	ReferrerName    string `json:"referrer_name,omitempty"`
	ProductCount    int64  `json:"product_count"`
}

func (h *MerchantHandler) enrich(list []models.Merchant) []merchantRow {
	global := GetGlobalMarkupRate(h.DB)
	refIDs := map[uint64]struct{}{}
	mIDs := make([]uint64, 0, len(list))
	for _, m := range list {
		mIDs = append(mIDs, m.ID)
		if m.ReferrerAgentID != nil {
			refIDs[*m.ReferrerAgentID] = struct{}{}
		}
	}
	refMap := map[uint64]string{}
	if len(refIDs) > 0 {
		ids := mapKeys(refIDs)
		var agents []models.Agent
		h.DB.Select("id, name").Where("id IN ?", ids).Find(&agents)
		for _, a := range agents {
			refMap[a.ID] = a.Name
		}
	}
	countMap := map[uint64]int64{}
	if len(mIDs) > 0 {
		type pc struct {
			MerchantID uint64
			Cnt        int64
		}
		var rows []pc
		h.DB.Model(&models.Product{}).Select("merchant_id, count(*) as cnt").
			Where("merchant_id IN ?", mIDs).Group("merchant_id").Scan(&rows)
		for _, r := range rows {
			countMap[r.MerchantID] = r.Cnt
		}
	}
	out := make([]merchantRow, 0, len(list))
	for _, m := range list {
		eff, src := EffectiveMarkup(&m, global)
		row := merchantRow{
			Merchant:        m,
			EffectiveMarkup: formatRatePercent(eff),
			MarkupSource:    src,
			ProductCount:    countMap[m.ID],
		}
		if m.ReferrerAgentID != nil {
			row.ReferrerName = refMap[*m.ReferrerAgentID]
		}
		out = append(out, row)
	}
	return out
}

func (h *MerchantHandler) List(c *gin.Context) {
	page, size, offset := pageParams(c)
	q := h.DB.Model(&models.Merchant{})
	if kw := strings.TrimSpace(c.Query("keyword")); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("name LIKE ? OR contact_phone LIKE ?", like, like)
	}
	if st := c.Query("status"); st != "" {
		q = q.Where("status = ?", st)
	}
	var total int64
	q.Count(&total)
	var list []models.Merchant
	q.Order("id desc").Offset(offset).Limit(size).Find(&list)
	Page(c, h.enrich(list), total, page, size)
}

func (h *MerchantHandler) Detail(c *gin.Context) {
	var m models.Merchant
	if err := h.DB.First(&m, c.Param("id")).Error; err != nil {
		Fail(c, http.StatusNotFound, "供货商不存在")
		return
	}
	OK(c, h.enrich([]models.Merchant{m})[0])
}

type merchantCreateReq struct {
	Name            string  `json:"name" binding:"required"`
	ContactName     string  `json:"contact_name" binding:"required"`
	ContactPhone    string  `json:"contact_phone" binding:"required"`
	CommissionMode  string  `json:"commission_mode"`
	ReferrerAgentID *uint64 `json:"referrer_agent_id"`
	MarkupRate      *string `json:"markup_rate"` // 可空：跟随统一加价；传空字符串也表示跟随
	Status          *int8   `json:"status"`
	TGAccount       *string  `json:"tg_account"`       // 可空
	DiscountPercent flexText `json:"discount_percent"` // 可空
}

func (h *MerchantHandler) parseOptionalMarkup(raw *string) (*decimal.Decimal, error) {
	if raw == nil {
		return nil, nil
	}
	text := strings.TrimSpace(*raw)
	if text == "" {
		return nil, nil
	}
	v, err := parseRateText(text)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (h *MerchantHandler) Create(c *gin.Context) {
	var req merchantCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "请填写供货商名称、联系人和电话")
		return
	}
	name := strings.TrimSpace(req.Name)
	contact := strings.TrimSpace(req.ContactName)
	phone := strings.TrimSpace(req.ContactPhone)
	if name == "" || utf8.RuneCountInString(name) > 64 {
		Fail(c, http.StatusBadRequest, "供货商名称无效")
		return
	}
	if contact == "" || utf8.RuneCountInString(contact) > 32 {
		Fail(c, http.StatusBadRequest, "联系人无效")
		return
	}
	if !phoneRe.MatchString(phone) {
		Fail(c, http.StatusBadRequest, "联系电话格式不正确")
		return
	}
	mode := normalizeMode(req.CommissionMode)
	if req.ReferrerAgentID != nil {
		var ag models.Agent
		if err := h.DB.First(&ag, *req.ReferrerAgentID).Error; err != nil {
			Fail(c, http.StatusBadRequest, "推荐代理不存在")
			return
		}
	}
	markup, err := h.parseOptionalMarkup(req.MarkupRate)
	if err != nil {
		Fail(c, http.StatusBadRequest, "单独加价"+err.Error())
		return
	}
	var tgPtr *string
	if req.TGAccount != nil && strings.TrimSpace(*req.TGAccount) != "" {
		tg, err := normalizeTG(*req.TGAccount)
		if err != nil {
			Fail(c, http.StatusBadRequest, err.Error())
			return
		}
		tgPtr = &tg
	}
	var discountPtr *decimal.Decimal
	if strings.TrimSpace(string(req.DiscountPercent)) != "" {
		d, err := parseDiscountPercent(string(req.DiscountPercent))
		if err != nil {
			Fail(c, http.StatusBadRequest, err.Error())
			return
		}
		discountPtr = &d
	}
	status := int8(1)
	if req.Status != nil {
		status = *req.Status
	}
	m := models.Merchant{
		TGAccount: tgPtr, DiscountPercent: discountPtr,
		Name: name, ContactName: contact, ContactPhone: phone,
		CommissionMode: mode, ReferrerAgentID: req.ReferrerAgentID,
		MarkupRate: markup, Status: status,
	}
	if err := h.DB.Create(&m).Error; err != nil {
		Fail(c, http.StatusInternalServerError, "创建失败")
		return
	}
	detail := "手动添加供货商"
	if tgPtr != nil {
		detail += "；TG=@" + *tgPtr
	}
	if discountPtr != nil {
		detail += "；" + formatDiscount(*discountPtr)
	}
	if markup != nil {
		detail += "；单独加价=" + formatRatePercent(*markup)
	} else {
		detail += "；跟随统一加价"
	}
	WriteOpLog(h.DB, c, "merchant", "create", fmt.Sprintf("#%d %s", m.ID, m.Name), detail)
	OK(c, h.enrich([]models.Merchant{m})[0])
}

type merchantUpdateReq struct {
	Name            string  `json:"name" binding:"required"`
	ContactName     string  `json:"contact_name" binding:"required"`
	ContactPhone    string  `json:"contact_phone" binding:"required"`
	CommissionMode  string  `json:"commission_mode"`
	ReferrerAgentID *uint64 `json:"referrer_agent_id"`
	MarkupRate      *string `json:"markup_rate"` // nil=不改；""=清除单独加价；有值=设置
	ClearMarkup     bool    `json:"clear_markup"`
	Status          *int8   `json:"status"`
}

func (h *MerchantHandler) Update(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var m models.Merchant
	if err := h.DB.First(&m, id).Error; err != nil {
		Fail(c, http.StatusNotFound, "供货商不存在")
		return
	}
	var req merchantUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "请填写供货商名称、联系人和电话")
		return
	}
	name := strings.TrimSpace(req.Name)
	contact := strings.TrimSpace(req.ContactName)
	phone := strings.TrimSpace(req.ContactPhone)
	if name == "" || utf8.RuneCountInString(name) > 64 {
		Fail(c, http.StatusBadRequest, "供货商名称无效")
		return
	}
	if contact == "" || utf8.RuneCountInString(contact) > 32 {
		Fail(c, http.StatusBadRequest, "联系人无效")
		return
	}
	if !phoneRe.MatchString(phone) {
		Fail(c, http.StatusBadRequest, "联系电话格式不正确")
		return
	}
	updates := map[string]interface{}{
		"name":             name,
		"contact_name":     contact,
		"contact_phone":    phone,
		"commission_mode":  normalizeMode(req.CommissionMode),
		"referrer_agent_id": req.ReferrerAgentID,
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if req.ClearMarkup {
		updates["markup_rate"] = nil
	} else if req.MarkupRate != nil {
		markup, err := h.parseOptionalMarkup(req.MarkupRate)
		if err != nil {
			Fail(c, http.StatusBadRequest, "单独加价"+err.Error())
			return
		}
		if markup == nil {
			updates["markup_rate"] = nil
		} else {
			updates["markup_rate"] = *markup
		}
	}
	if err := h.DB.Model(&m).Updates(updates).Error; err != nil {
		Fail(c, http.StatusInternalServerError, "更新失败")
		return
	}
	h.DB.First(&m, id)
	WriteOpLog(h.DB, c, "merchant", "update", fmt.Sprintf("#%d %s", m.ID, m.Name), "更新供货商资料/加价")
	OK(c, h.enrich([]models.Merchant{m})[0])
}

type merchantMarkupReq struct {
	MarkupRate  *string `json:"markup_rate"`
	ClearMarkup bool    `json:"clear_markup"`
}

func (h *MerchantHandler) SetMarkup(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var m models.Merchant
	if err := h.DB.First(&m, id).Error; err != nil {
		Fail(c, http.StatusNotFound, "供货商不存在")
		return
	}
	var req merchantMarkupReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "参数无效")
		return
	}
	if req.ClearMarkup || (req.MarkupRate != nil && strings.TrimSpace(*req.MarkupRate) == "") {
		if err := h.DB.Model(&m).Update("markup_rate", nil).Error; err != nil {
			Fail(c, http.StatusInternalServerError, "清除单独加价失败")
			return
		}
		h.DB.First(&m, id)
		WriteOpLog(h.DB, c, "merchant", "markup", fmt.Sprintf("#%d %s", m.ID, m.Name), "清除单独加价，跟随统一加价")
		OK(c, h.enrich([]models.Merchant{m})[0])
		return
	}
	if req.MarkupRate == nil {
		Fail(c, http.StatusBadRequest, "请填写单独加价或选择跟随统一加价")
		return
	}
	markup, err := h.parseOptionalMarkup(req.MarkupRate)
	if err != nil || markup == nil {
		Fail(c, http.StatusBadRequest, "单独加价请填写 0 到 1 之间的小数，如 0.25")
		return
	}
	if err := h.DB.Model(&m).Update("markup_rate", *markup).Error; err != nil {
		Fail(c, http.StatusInternalServerError, "设置单独加价失败")
		return
	}
	h.DB.First(&m, id)
	WriteOpLog(h.DB, c, "merchant", "markup", fmt.Sprintf("#%d %s", m.ID, m.Name), "单独加价="+formatRatePercent(*markup))
	OK(c, h.enrich([]models.Merchant{m})[0])
}
