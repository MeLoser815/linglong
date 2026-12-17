package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/meloser815/commission-site/internal/auth"
	"github.com/meloser815/commission-site/internal/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type AgentManageHandler struct {
	DB *gorm.DB
}

type agentRow struct {
	models.Agent
	ParentName string `json:"parent_name"`
	GradeLabel string `json:"grade_label"`
	Username   string `json:"username"`
}

func gradeLabel(g int) string {
	switch g {
	case 2:
		return "银牌"
	case 3:
		return "金牌"
	default:
		return "普通"
	}
}

func (h *AgentManageHandler) attachMeta(list []models.Agent) []agentRow {
	parentIDs := map[uint64]struct{}{}
	userIDs := map[uint64]struct{}{}
	for _, a := range list {
		if a.ParentID != nil {
			parentIDs[*a.ParentID] = struct{}{}
		}
		if a.UserID != nil {
			userIDs[*a.UserID] = struct{}{}
		}
	}
	nameMap := map[uint64]string{}
	if len(parentIDs) > 0 {
		ids := make([]uint64, 0, len(parentIDs))
		for id := range parentIDs {
			ids = append(ids, id)
		}
		var parents []models.Agent
		h.DB.Select("id, name").Where("id IN ?", ids).Find(&parents)
		for _, p := range parents {
			nameMap[p.ID] = p.Name
		}
	}
	userMap := map[uint64]string{}
	if len(userIDs) > 0 {
		ids := make([]uint64, 0, len(userIDs))
		for id := range userIDs {
			ids = append(ids, id)
		}
		var users []models.User
		h.DB.Select("id, username").Where("id IN ?", ids).Find(&users)
		for _, u := range users {
			userMap[u.ID] = u.Username
		}
	}
	out := make([]agentRow, 0, len(list))
	for _, ag := range list {
		r := agentRow{Agent: ag, GradeLabel: gradeLabel(ag.Grade)}
		if ag.ParentID != nil {
			r.ParentName = nameMap[*ag.ParentID]
		}
		if ag.UserID != nil {
			r.Username = userMap[*ag.UserID]
		}
		out = append(out, r)
	}
	return out
}

func (h *AgentManageHandler) List(c *gin.Context) {
	page, size, offset := pageParams(c)
	q := h.DB.Model(&models.Agent{})
	if kw := strings.TrimSpace(c.Query("keyword")); kw != "" {
		like := "%" + kw + "%"
		q = q.Joins("LEFT JOIN users ON users.id = agents.user_id").
			Where("agents.name LIKE ? OR users.username LIKE ?", like, like)
	}
	if st := c.Query("status"); st != "" {
		q = q.Where("agents.status = ?", st)
	}
	if g := c.Query("grade"); g != "" {
		q = q.Where("agents.grade = ?", g)
	}
	var total int64
	q.Count(&total)
	var list []models.Agent
	q.Select("agents.*").Order("agents.level asc, agents.id asc").Offset(offset).Limit(size).Find(&list)
	Page(c, h.attachMeta(list), total, page, size)
}

func (h *AgentManageHandler) Options(c *gin.Context) {
	q := h.DB.Model(&models.Agent{}).Select("id, user_id, name, parent_id, level, grade, rate, path, status")
	if c.Query("active_only") == "1" {
		q = q.Where("status = 1")
	}
	var list []models.Agent
	q.Order("level asc, id asc").Find(&list)
	OK(c, h.attachMeta(list))
}

type agentCreateReq struct {
	Name     string           `json:"name" binding:"required"`
	ParentID *uint64          `json:"parent_id"`
	Grade    int              `json:"grade"`
	Status   *int8            `json:"status"`
	Rate     *decimal.Decimal `json:"rate"`
}

func parseRate(r *decimal.Decimal, fallback decimal.Decimal) (decimal.Decimal, error) {
	if r == nil {
		return fallback, nil
	}
	if r.IsNegative() || r.GreaterThan(decimal.NewFromInt(1)) {
		return decimal.Zero, fmt.Errorf("费率需在 0 到 1 之间（即 0%%~100%%）")
	}
	return *r, nil
}

func (h *AgentManageHandler) createAgentAccount(agent *models.Agent) (string, error) {
	username := fmt.Sprintf("agent%02d", agent.ID)
	var n int64
	h.DB.Model(&models.User{}).Where("username = ?", username).Count(&n)
	if n > 0 {
		username = fmt.Sprintf("agent%d", agent.ID)
	}
	hash, err := auth.HashPassword("agent123")
	if err != nil {
		return "", err
	}
	u := models.User{
		Username:     username,
		PasswordHash: hash,
		DisplayName:  agent.Name,
		Role:         "agent",
		Status:       1,
	}
	if err := h.DB.Create(&u).Error; err != nil {
		return "", err
	}
	if err := h.DB.Model(agent).Update("user_id", u.ID).Error; err != nil {
		return "", err
	}
	agent.UserID = &u.ID
	return username, nil
}

func (h *AgentManageHandler) Create(c *gin.Context) {
	var req agentCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "请填写代理名称")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || len([]rune(name)) > 128 {
		Fail(c, http.StatusBadRequest, "代理名称无效")
		return
	}
	grade := req.Grade
	if grade < 1 || grade > 3 {
		grade = 1
	}
	status := int8(1)
	if req.Status != nil {
		status = *req.Status
	}
	rate, err := parseRate(req.Rate, defaultRateForGrade(grade))
	if err != nil {
		Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	agent := models.Agent{Name: name, Grade: grade, Status: status, Level: 1, Rate: rate}
	if req.ParentID != nil {
		var parent models.Agent
		if err := h.DB.First(&parent, *req.ParentID).Error; err != nil {
			Fail(c, http.StatusBadRequest, "上级代理不存在")
			return
		}
		if parent.Status != 1 {
			Fail(c, http.StatusBadRequest, "上级代理已停用，不能挂靠")
			return
		}
		agent.ParentID = req.ParentID
		agent.Level = parent.Level + 1
	}

	if err := h.DB.Create(&agent).Error; err != nil {
		Fail(c, http.StatusInternalServerError, "创建失败")
		return
	}
	if agent.ParentID != nil {
		var parent models.Agent
		h.DB.First(&parent, *agent.ParentID)
		agent.Path = fmt.Sprintf("%s/%d", parent.Path, agent.ID)
	} else {
		agent.Path = fmt.Sprintf("/%d", agent.ID)
	}
	h.DB.Model(&agent).Update("path", agent.Path)

	username, err := h.createAgentAccount(&agent)
	if err != nil {
		Fail(c, http.StatusInternalServerError, "创建代理账号失败: "+err.Error())
		return
	}

	WriteOpLog(h.DB, c, "agent", "create", fmt.Sprintf("#%d %s", agent.ID, agent.Name),
		fmt.Sprintf("账号=%s 等级=%s 费率=%s 层级=L%d", username, gradeLabel(agent.Grade), formatRatePercent(agent.Rate), agent.Level))
	OK(c, h.attachMeta([]models.Agent{agent})[0])
}

type agentUpdateReq struct {
	Name   string           `json:"name" binding:"required"`
	Grade  int              `json:"grade"`
	Status *int8            `json:"status"`
	Rate   *decimal.Decimal `json:"rate"`
}

func (h *AgentManageHandler) Update(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var agent models.Agent
	if err := h.DB.First(&agent, id).Error; err != nil {
		Fail(c, http.StatusNotFound, "代理不存在")
		return
	}
	var req agentUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "请填写代理名称")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || len([]rune(name)) > 128 {
		Fail(c, http.StatusBadRequest, "代理名称无效")
		return
	}
	oldGrade := agent.Grade
	grade := req.Grade
	if grade < 1 || grade > 3 {
		grade = agent.Grade
	}
	updates := map[string]interface{}{
		"name":  name,
		"grade": grade,
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}

	if req.Rate != nil {
		parsed, err := parseRate(req.Rate, agent.Rate)
		if err != nil {
			Fail(c, http.StatusBadRequest, err.Error())
			return
		}
		updates["rate"] = parsed
	} else if grade != oldGrade && rateEqual(agent.Rate, defaultRateForGrade(oldGrade)) {
		updates["rate"] = defaultRateForGrade(grade)
	}

	if err := h.DB.Model(&agent).Updates(updates).Error; err != nil {
		Fail(c, http.StatusInternalServerError, "更新失败")
		return
	}
	h.DB.First(&agent, id)
	WriteOpLog(h.DB, c, "agent", "update", fmt.Sprintf("#%d %s", agent.ID, agent.Name),
		fmt.Sprintf("等级=%s 费率=%s 状态=%d", gradeLabel(agent.Grade), formatRatePercent(agent.Rate), agent.Status))
	OK(c, h.attachMeta([]models.Agent{agent})[0])
}

type agentStatusReq struct {
	Status *int8 `json:"status" binding:"required"`
}

func (h *AgentManageHandler) SetStatus(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var agent models.Agent
	if err := h.DB.First(&agent, id).Error; err != nil {
		Fail(c, http.StatusNotFound, "代理不存在")
		return
	}
	var req agentStatusReq
	if err := c.ShouldBindJSON(&req); err != nil || req.Status == nil || (*req.Status != 0 && *req.Status != 1) {
		Fail(c, http.StatusBadRequest, "状态只能是 0 或 1")
		return
	}
	st := *req.Status
	if err := h.DB.Model(&agent).Update("status", st).Error; err != nil {
		Fail(c, http.StatusInternalServerError, "更新状态失败")
		return
	}
	agent.Status = st
	action := "enable"
	label := "启用"
	if st == 0 {
		action = "disable"
		label = "停用"
	}
	WriteOpLog(h.DB, c, "agent", action, fmt.Sprintf("#%d %s", agent.ID, agent.Name), label+"代理")
	OK(c, h.attachMeta([]models.Agent{agent})[0])
}
