package handlers

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/meloser815/commission-site/internal/models"
	"gorm.io/gorm"
)

type OperationLogHandler struct {
	DB *gorm.DB
}

func (h *OperationLogHandler) List(c *gin.Context) {
	page, size, offset := pageParams(c)
	q := h.DB.Model(&models.OperationLog{})
	if op := strings.TrimSpace(c.Query("operator")); op != "" {
		q = q.Where("operator_name LIKE ?", "%"+op+"%")
	}
	if mod := strings.TrimSpace(c.Query("module")); mod != "" {
		q = q.Where("module = ?", mod)
	}
	if kw := strings.TrimSpace(c.Query("keyword")); kw != "" {
		like := "%"+kw+"%"
		q = q.Where("target LIKE ? OR detail LIKE ? OR action LIKE ?", like, like, like)
	}
	if from := c.Query("from"); from != "" {
		q = q.Where("created_at >= ?", from)
	}
	if to := c.Query("to"); to != "" {
		q = q.Where("created_at <= ?", to+" 23:59:59")
	}
	var total int64
	q.Count(&total)
	var list []models.OperationLog
	q.Order("id desc").Offset(offset).Limit(size).Find(&list)
	Page(c, list, total, page, size)
}
