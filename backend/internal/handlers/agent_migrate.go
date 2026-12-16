package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/meloser815/commission-site/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AgentMigrateHandler struct {
	DB *gorm.DB
}

type migrateReq struct {
	AgentID     uint64  `json:"agent_id" binding:"required"`
	NewParentID *uint64 `json:"new_parent_id"`
}

type migratePreview struct {
	AgentID            uint64  `json:"agent_id"`
	AgentName          string  `json:"agent_name"`
	OldParentID        *uint64 `json:"old_parent_id"`
	OldParentName      string  `json:"old_parent_name"`
	NewParentID        *uint64 `json:"new_parent_id"`
	NewParentName      string  `json:"new_parent_name"`
	AffectedDescendants int    `json:"affected_descendants"`
	NewLevel           int     `json:"new_level"`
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

func (h *AgentMigrateHandler) validateMigrate(agentID uint64, newParentID *uint64) (*models.Agent, *models.Agent, error) {
	var agent models.Agent
	if err := h.DB.First(&agent, agentID).Error; err != nil {
		return nil, nil, fmt.Errorf("代理不存在")
	}
	if newParentID != nil && *newParentID == agentID {
		return nil, nil, fmt.Errorf("不能将代理迁移到自己名下")
	}
	var newParent *models.Agent
	if newParentID != nil {
		var p models.Agent
		if err := h.DB.First(&p, *newParentID).Error; err != nil {
			return nil, nil, fmt.Errorf("新上级不存在")
		}
		if p.Status != 1 {
			return nil, nil, fmt.Errorf("新上级已停用")
		}
		// 成环：新上级是自己的下级
		if strings.HasPrefix(p.Path+"/", agent.Path+"/") {
			return nil, nil, fmt.Errorf("不能迁移到自己的下级（会形成环）")
		}
		newParent = &p
	}
	return &agent, newParent, nil
}

func (h *AgentMigrateHandler) buildPreview(agent *models.Agent, newParent *models.Agent) migratePreview {
	pv := migratePreview{
		AgentID:             agent.ID,
		AgentName:           agent.Name,
		OldParentID:         agent.ParentID,
		OldParentName:       h.agentName(agent.ParentID),
		AffectedDescendants: int(h.countDescendants(agent.Path)),
	}
	if newParent != nil {
		id := newParent.ID
		pv.NewParentID = &id
		pv.NewParentName = newParent.Name
		pv.NewLevel = newParent.Level + 1
	} else {
		pv.NewParentName = "（顶级）"
		pv.NewLevel = 1
	}
	return pv
}

func (h *AgentMigrateHandler) Preview(c *gin.Context) {
	var req migrateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "请选择要迁移的代理")
		return
	}
	agent, newParent, err := h.validateMigrate(req.AgentID, req.NewParentID)
	if err != nil {
		Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	OK(c, h.buildPreview(agent, newParent))
}

func (h *AgentMigrateHandler) Execute(c *gin.Context) {
	var req migrateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "请选择要迁移的代理")
		return
	}
	agent, newParent, err := h.validateMigrate(req.AgentID, req.NewParentID)
	if err != nil {
		Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	// 若上级未变，直接返回预览
	same := (agent.ParentID == nil && newParent == nil) ||
		(agent.ParentID != nil && newParent != nil && *agent.ParentID == newParent.ID)
	if same {
		Fail(c, http.StatusBadRequest, "新上级与当前上级相同，无需迁移")
		return
	}

	preview := h.buildPreview(agent, newParent)
	oldPath := agent.Path
	oldParentID := agent.ParentID
	oldParentName := preview.OldParentName

	err = h.DB.Transaction(func(tx *gorm.DB) error {
		var locked models.Agent
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&locked, agent.ID).Error; err != nil {
			return err
		}
		var newLevel int
		var newPath string
		var newPID *uint64
		if newParent != nil {
			id := newParent.ID
			newPID = &id
			newLevel = newParent.Level + 1
			newPath = fmt.Sprintf("%s/%d", newParent.Path, locked.ID)
		} else {
			newLevel = 1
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

		// 更新所有下级 path / level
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
