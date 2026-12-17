package handlers

import (
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/meloser815/commission-site/internal/models"
	"gorm.io/gorm"
)

type ApplicationHandler struct {
	DB *gorm.DB
}

type submitApplicationReq struct {
	Name            string  `json:"name" binding:"required"`
	ContactName     string  `json:"contact_name" binding:"required"`
	ContactPhone    string  `json:"contact_phone" binding:"required"`
	ReferrerAgentID *uint64 `json:"referrer_agent_id"`
	CommissionMode  string  `json:"commission_mode"`
	Remark          string  `json:"remark"`
	TGAccount       string   `json:"tg_account"`
	DiscountPercent flexText `json:"discount_percent"`
}

var phoneRe = regexp.MustCompile(`^1\d{10}$|^0\d{2,3}-?\d{7,8}$|^\d{5,20}$`)

func normalizeMode(m string) string {
	m = strings.TrimSpace(strings.ToLower(m))
	if m == models.ModeLevel {
		return models.ModeLevel
	}
	return models.ModeAgent
}

// Submit 公开提交商户入驻申请（无需登录）
func (h *ApplicationHandler) Submit(c *gin.Context) {
	var req submitApplicationReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "请填写商户名称、联系人和电话")
		return
	}
	name := strings.TrimSpace(req.Name)
	contact := strings.TrimSpace(req.ContactName)
	phone := strings.TrimSpace(req.ContactPhone)
	if name == "" || utf8.RuneCountInString(name) > 64 {
		Fail(c, http.StatusBadRequest, "商户名称无效")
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
	tg, err := normalizeTG(req.TGAccount)
	if err != nil {
		Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	discount, err := parseDiscountPercent(string(req.DiscountPercent))
	if err != nil {
		Fail(c, http.StatusBadRequest, err.Error())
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
	var pending int64
	h.DB.Model(&models.MerchantApplication{}).
		Where("contact_phone = ? AND status = ?", phone, "pending").Count(&pending)
	if pending > 0 {
		Fail(c, http.StatusConflict, "该电话已有待审核申请，请勿重复提交")
		return
	}

	app := models.MerchantApplication{
		Name:            name,
		ContactName:     contact,
		ContactPhone:    phone,
		TGAccount:       &tg,
		DiscountPercent: &discount,
		ReferrerAgentID: req.ReferrerAgentID,
		CommissionMode:  mode,
		Status:          "pending",
		Remark:          strings.TrimSpace(req.Remark),
	}
	if err := h.DB.Create(&app).Error; err != nil {
		Fail(c, http.StatusInternalServerError, "提交失败")
		return
	}
	OK(c, app)
}

// List 管理员审核列表
func (h *ApplicationHandler) List(c *gin.Context) {
	page, size, offset := pageParams(c)
	q := h.DB.Model(&models.MerchantApplication{})
	if st := c.Query("status"); st != "" {
		q = q.Where("status = ?", st)
	}
	if kw := strings.TrimSpace(c.Query("keyword")); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("name LIKE ? OR contact_phone LIKE ?", like, like)
	}
	var total int64
	q.Count(&total)
	var list []models.MerchantApplication
	q.Order("id desc").Offset(offset).Limit(size).Find(&list)
	h.attachNames(list)
	Page(c, list, total, page, size)
}

// Detail 申请详情
func (h *ApplicationHandler) Detail(c *gin.Context) {
	var app models.MerchantApplication
	if err := h.DB.First(&app, c.Param("id")).Error; err != nil {
		Fail(c, http.StatusNotFound, "申请不存在")
		return
	}
	list := []models.MerchantApplication{app}
	h.attachNames(list)
	OK(c, list[0])
}

type rejectReq struct {
	Reason string `json:"reason" binding:"required"`
}

// Approve 审核通过：创建商户并绑定推荐代理与分佣模式
func (h *ApplicationHandler) Approve(c *gin.Context) {
	uid, _ := c.Get("user_id")
	reviewerID, _ := uid.(uint64)

	var app models.MerchantApplication
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(forUpdate()).First(&app, c.Param("id")).Error; err != nil {
			return err
		}
		if app.Status != "pending" {
			return errAlreadyReviewed
		}
		m := models.Merchant{
			Name:            app.Name,
			ContactName:     app.ContactName,
			ContactPhone:    app.ContactPhone,
			TGAccount:       app.TGAccount,
			DiscountPercent: app.DiscountPercent,
			CommissionMode:  app.CommissionMode,
			ReferrerAgentID: app.ReferrerAgentID,
			Status:          1,
		}
		if err := tx.Create(&m).Error; err != nil {
			return err
		}
		now := time.Now()
		app.Status = "approved"
		app.ReviewerID = &reviewerID
		app.ReviewedAt = &now
		app.MerchantID = &m.ID
		return tx.Save(&app).Error
	})
	if err == errAlreadyReviewed {
		Fail(c, http.StatusConflict, "该申请已审核，不能重复处理")
		return
	}
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, http.StatusNotFound, "申请不存在")
			return
		}
		Fail(c, http.StatusInternalServerError, "审核失败")
		return
	}
	WriteOpLog(h.DB, c, "application", "approve", app.Name, "入驻申请通过")
	list := []models.MerchantApplication{app}
	h.attachNames(list)
	OK(c, list[0])
}

// Reject 审核拒绝
func (h *ApplicationHandler) Reject(c *gin.Context) {
	uid, _ := c.Get("user_id")
	reviewerID, _ := uid.(uint64)
	var req rejectReq
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Reason) == "" {
		Fail(c, http.StatusBadRequest, "请填写拒绝原因")
		return
	}

	var app models.MerchantApplication
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(forUpdate()).First(&app, c.Param("id")).Error; err != nil {
			return err
		}
		if app.Status != "pending" {
			return errAlreadyReviewed
		}
		now := time.Now()
		app.Status = "rejected"
		app.RejectReason = strings.TrimSpace(req.Reason)
		app.ReviewerID = &reviewerID
		app.ReviewedAt = &now
		return tx.Save(&app).Error
	})
	if err == errAlreadyReviewed {
		Fail(c, http.StatusConflict, "该申请已审核，不能重复处理")
		return
	}
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, http.StatusNotFound, "申请不存在")
			return
		}
		Fail(c, http.StatusInternalServerError, "拒绝失败")
		return
	}
	WriteOpLog(h.DB, c, "application", "reject", app.Name, "入驻申请拒绝: "+app.RejectReason)
	list := []models.MerchantApplication{app}
	h.attachNames(list)
	OK(c, list[0])
}

func (h *ApplicationHandler) attachNames(list []models.MerchantApplication) {
	agentIDs := map[uint64]struct{}{}
	userIDs := map[uint64]struct{}{}
	for _, a := range list {
		if a.ReferrerAgentID != nil {
			agentIDs[*a.ReferrerAgentID] = struct{}{}
		}
		if a.ReviewerID != nil {
			userIDs[*a.ReviewerID] = struct{}{}
		}
	}
	aMap := map[uint64]string{}
	uMap := map[uint64]string{}
	if len(agentIDs) > 0 {
		ids := mapKeys(agentIDs)
		var agents []models.Agent
		h.DB.Select("id, name").Where("id IN ?", ids).Find(&agents)
		for _, a := range agents {
			aMap[a.ID] = a.Name
		}
	}
	if len(userIDs) > 0 {
		ids := mapKeys(userIDs)
		var users []models.User
		h.DB.Select("id, display_name, username").Where("id IN ?", ids).Find(&users)
		for _, u := range users {
			if u.DisplayName != "" {
				uMap[u.ID] = u.DisplayName
			} else {
				uMap[u.ID] = u.Username
			}
		}
	}
	for i := range list {
		if list[i].ReferrerAgentID != nil {
			list[i].ReferrerName = aMap[*list[i].ReferrerAgentID]
		}
		if list[i].ReviewerID != nil {
			list[i].ReviewerName = uMap[*list[i].ReviewerID]
		}
	}
}

func mapKeys(m map[uint64]struct{}) []uint64 {
	out := make([]uint64, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
