package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/meloser815/commission-site/internal/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type RuleHandler struct {
	DB *gorm.DB
}

// List 分佣规则；?mode=agent|level 可筛选
func (h *RuleHandler) List(c *gin.Context) {
	q := h.DB.Model(&models.CommissionRule{})
	if mode := c.Query("mode"); mode != "" {
		q = q.Where("mode = ?", normalizeMode(mode))
	}
	var list []models.CommissionRule
	q.Order("mode asc, level asc").Find(&list)
	OK(c, list)
}

// Modes 返回两种模式及其规则说明
func (h *RuleHandler) Modes(c *gin.Context) {
	var list []models.CommissionRule
	h.DB.Where("status = 1").Order("mode asc, level asc").Find(&list)
	agentRules, levelRules := []models.CommissionRule{}, []models.CommissionRule{}
	for _, r := range list {
		if r.Mode == models.ModeLevel {
			levelRules = append(levelRules, r)
		} else {
			agentRules = append(agentRules, r)
		}
	}
	OK(c, gin.H{
		"modes": []gin.H{
			{
				"mode":        models.ModeAgent,
				"name":        "代理模式",
				"description": "按代理上下级链路距离分佣：直推拿一级、上级二级、再上级三级",
				"rules":       agentRules,
			},
			{
				"mode":        models.ModeLevel,
				"name":        "等级模式",
				"description": "仅直推代理按自身等级（普通/银牌/金牌）拿对应比例，不沿上下级分摊",
				"rules":       levelRules,
			},
		},
	})
}

type updateRuleReq struct {
	Name        *string `json:"name"`
	Rate        *string `json:"rate"`
	Description *string `json:"description"`
	Status      *int8   `json:"status"`
}

// Update 更新单条规则（管理员）
func (h *RuleHandler) Update(c *gin.Context) {
	var rule models.CommissionRule
	if err := h.DB.First(&rule, c.Param("id")).Error; err != nil {
		Fail(c, http.StatusNotFound, "规则不存在")
		return
	}
	var req updateRuleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if req.Name != nil {
		rule.Name = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		rule.Description = strings.TrimSpace(*req.Description)
	}
	if req.Status != nil {
		rule.Status = *req.Status
	}
	if req.Rate != nil {
		rate, err := decimal.NewFromString(strings.TrimSpace(*req.Rate))
		if err != nil || rate.IsNegative() || rate.GreaterThan(decimal.NewFromInt(1)) {
			Fail(c, http.StatusBadRequest, "比例需在 0~1 之间")
			return
		}
		rule.Rate = rate
	}
	if err := h.DB.Save(&rule).Error; err != nil {
		Fail(c, http.StatusInternalServerError, "保存失败")
		return
	}
	WriteOpLog(h.DB, c, "rules", "update", rule.Name, "更新分佣规则")
	OK(c, rule)
}
