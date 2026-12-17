package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/meloser815/commission-site/internal/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AgentMigrateHandler struct {
	DB *gorm.DB
}

type migrateReq struct {
	AgentID          uint64 `json:"agent_id" binding:"required"`
	MigrateToTop     bool   `json:"migrate_to_top"`
	ParentUsername   string `json:"parent_username"`
	ParentInviteCode string `json:"parent_invite_code"`
}

type migratePreview struct {
	AgentID             uint64           `json:"agent_id"`
	AgentName           string           `json:"agent_name"`
	AgentRate           decimal.Decimal  `json:"agent_rate"`
	OldParentID         *uint64          `json:"old_parent_id"`
	OldParentName       string           `json:"old_parent_name"`
	NewParentID         *uint64          `json:"new_parent_id"`
	NewParentName       string           `json:"new_parent_name"`
	NewParentUsername   string           `json:"new_parent_username,omitempty"`
	NewParentRate       *decimal.Decimal `json:"new_parent_rate,omitempty"`
	RateSatisfied       bool             `json:"rate_satisfied"`
	AffectedDescendants int              `json:"affected_descendants"`
	NewLevel            int              `json:"new_level"`
}

func (h *AgentMigrateHandler) agentName(id *uint64) string {
	if id == nil {
		return "（顶级）"
	}
	var a models.Agent
	if err := h.DB.Select("name").First(&a, *id).Error; err != nil {
		return ""
	}
	return a.Name
}

func (h *AgentMigrateHandler) countDescendants(path string) int64 {
	var n int64
	h.DB.Model(&models.Agent{}).Where("path LIKE ?", path+"/%").Count(&n)
	return n
}

func (h *AgentMigrateHandler) resolveParentByInvite(username, inviteCode string) (*models.Agent, *models.User, error) {
	username = strings.TrimSpace(username)
	code := normalizeInviteCode(inviteCode)
	if username == "" || code == "" {
		return nil, nil, fmt.Errorf("请同时填写上级账号和上级邀请码")
	}
	var user models.User
	if err := h.DB.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, nil, fmt.Errorf("上级账号不存在")
	}
	if user.InviteCode == nil || strings.TrimSpace(*user.InviteCode) == "" {
		return nil, nil, fmt.Errorf("上级未开启邀请码")
	}
	if normalizeInviteCode(*user.InviteCode) != code {
		return nil, nil, fmt.Errorf("账号与邀请码不匹配")
	}
	var agent models.Agent
	if err := h.DB.Where("user_id = ?", user.ID).First(&agent).Error; err != nil {
		return nil, nil, fmt.Errorf("该账号不是代理，无法作为上级")
	}
	return &agent, &user, nil
}

func (h *AgentMigrateHandler) validateMigrate(agentID uint64, newParent *models.Agent) (*models.Agent, error) {
	var agent models.Agent
	if err := h.DB.First(&agent, agentID).Error; err != nil {
		return nil, fmt.Errorf("代理不存在")
	}
	if newParent != nil {
		if newParent.ID == agentID {
			return nil, fmt.Errorf("不能将代理迁移到自己名下")
		}
		if newParent.Status != 1 {
			return nil, fmt.Errorf("新上级已停用")
		}
		if strings.HasPrefix(newParent.Path+"/", agent.Path+"/") {
			return nil, fmt.Errorf("不能迁移到自己的下级（会形成环）")
		}
		if newParent.Rate.LessThan(agent.Rate) {
			return nil, fmt.Errorf("新上级费率必须大于或等于自己的费率（当前 %s，上级 %s）", formatRatePercent(agent.Rate), formatRatePercent(newParent.Rate))
		}
	}
	return &agent, nil
}

func (h *AgentMigrateHandler) buildPreview(agent *models.Agent, newParent *models.Agent, parentUser *models.User) migratePreview {
	pv := migratePreview{
		AgentID:             agent.ID,
		AgentName:           agent.Name,
		AgentRate:           agent.Rate,
		OldParentID:         agent.ParentID,
		OldParentName:       h.agentName(agent.ParentID),
		AffectedDescendants: int(h.countDescendants(agent.Path)),
		RateSatisfied:       true,
	}
	if newParent != nil {
		id := newParent.ID
		rate := newParent.Rate
		pv.NewParentID = &id
		pv.NewParentName = newParent.Name
		pv.NewParentRate = &rate
		pv.NewLevel = newParent.Level + 1
		pv.RateSatisfied = !newParent.Rate.LessThan(agent.Rate)
		if parentUser != nil {
			pv.NewParentUsername = parentUser.Username
		}
	} else {
		pv.NewParentName = "（顶级）"
		pv.NewLevel = 1
	}
	return pv
}

func (h *AgentMigrateHandler) resolveReq(req migrateReq) (*models.Agent, *models.User, error) {
	if req.MigrateToTop {
		return nil, nil, nil
	}
	return h.resolveParentByInvite(req.ParentUsername, req.ParentInviteCode)
}

func (h *AgentMigrateHandler) Preview(c *gin.Context) {
	var req migrateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "请选择要迁移的代理")
		return
	}
	newParent, parentUser, err := h.resolveReq(req)
	if err != nil {
		Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	agent, err := h.validateMigrate(req.AgentID, newParent)
	if err != nil {
		Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	OK(c, h.buildPreview(agent, newParent, parentUser))
}

func (h *AgentMigrateHandler) Execute(c *gin.Context) {
	var req migrateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "请选择要迁移的代理")
		return
	}
	newParent, parentUser, err := h.resolveReq(req)
	if err != nil {
		Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	agent, err := h.validateMigrate(req.AgentID, newParent)
	if err != nil {
		Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	same := (agent.ParentID == nil && newParent == nil) ||
		(agent.ParentID != nil && newParent != nil && *agent.ParentID == newParent.ID)
	if same {
		Fail(c, http.StatusBadRequest, "新上级与当前上级相同，无需迁移")
		return
	}

	preview := h.buildPreview(agent, newParent, parentUser)
	oldPath := agent.Path
	oldParentID := agent.ParentID
	oldParentName := preview.OldParentName

	err = h.DB.Transaction(func(tx *gorm.DB) error {
		var locked models.Agent
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&locked, agent.ID).Error; err != nil {
			return err
		}
		var newPID *uint64
		newLevel := 1
		newPath := ""
		if newParent != nil {
			var p models.Agent
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&p, newParent.ID).Error; err != nil {
				return err
			}
			id := p.ID
			newPID = &id
			newLevel = p.Level + 1
			newPath = fmt.Sprintf("%s/%d", p.Path, locked.ID)
		} else {
			newPath = fmt.Sprintf("/%d", locked.ID)
		}
		levelDelta := newLevel - locked.Level
		if err := tx.Model(&locked).Updates(map[string]interface{}{
			"parent_id": newPID,
			"level":     newLevel,
			"path":      newPath,
		}).Error; err != nil {
			return err
		}

		var descendants []models.Agent
		if err := tx.Where("path LIKE ?", oldPath+"/%").Find(&descendants).Error; err != nil {
			return err
		}
		for _, d := range descendants {
			suffix := strings.TrimPrefix(d.Path, oldPath)
			dPath := newPath + suffix
			dLevel := d.Level + levelDelta
			if err := tx.Model(&models.Agent{}).Where("id = ?", d.ID).Updates(map[string]interface{}{
				"path":  dPath,
				"level": dLevel,
			}).Error; err != nil {
				return err
			}
		}

		uid, uname := operatorFromCtx(c)
		rec := models.AgentMigration{
			AgentID:             locked.ID,
			AgentName:           locked.Name,
			OldParentID:         oldParentID,
			OldParentName:       oldParentName,
			NewParentID:         newPID,
			NewParentName:       preview.NewParentName,
			OperatorID:          uid,
			OperatorName:        uname,
			AffectedDescendants: preview.AffectedDescendants,
		}
		if err := tx.Create(&rec).Error; err != nil {
			return err
		}
		preview.AffectedDescendants = rec.AffectedDescendants
		return nil
	})
	if err != nil {
		Fail(c, http.StatusInternalServerError, "迁移失败: "+err.Error())
		return
	}

	detail := fmt.Sprintf("%s → %s，影响下级 %d 人", oldParentName, preview.NewParentName, preview.AffectedDescendants)
	WriteOpLog(h.DB, c, "agent_migrate", "migrate", fmt.Sprintf("#%d %s", preview.AgentID, preview.AgentName), detail)
	OK(c, preview)
}

func (h *AgentMigrateHandler) History(c *gin.Context) {
	page, size, offset := pageParams(c)
	q := h.DB.Model(&models.AgentMigration{})
	if aid := c.Query("agent_id"); aid != "" {
		q = q.Where("agent_id = ?", aid)
	}
	var total int64
	q.Count(&total)
	var list []models.AgentMigration
	q.Order("id desc").Offset(offset).Limit(size).Find(&list)
	Page(c, list, total, page, size)
}
