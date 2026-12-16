package handlers

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/meloser815/commission-site/internal/models"
	"gorm.io/gorm"
)

func clientIP(c *gin.Context) string {
	if c == nil {
		return ""
	}
	ip := c.ClientIP()
	if ip == "" {
		ip = c.GetHeader("X-Real-IP")
	}
	return ip
}

func operatorFromCtx(c *gin.Context) (uint64, string) {
	if c == nil {
		return 0, ""
	}
	var uid uint64
	if v, ok := c.Get("user_id"); ok {
		switch t := v.(type) {
		case uint64:
			uid = t
		case int:
			uid = uint64(t)
		case float64:
			uid = uint64(t)
		}
	}
	name, _ := c.Get("username")
	uname, _ := name.(string)
	return uid, uname
}

// WriteOpLog 写入操作日志（失败不影响主流程）
func WriteOpLog(db *gorm.DB, c *gin.Context, module, action, target, detail string) {
	if db == nil {
		return
	}
	uid, uname := operatorFromCtx(c)
	if uname == "" && uid > 0 {
		var u models.User
		if err := db.Select("username, display_name").First(&u, uid).Error; err == nil {
			if u.DisplayName != "" {
				uname = u.DisplayName
			} else {
				uname = u.Username
			}
		}
	}
	log := models.OperationLog{
		OperatorID:   uid,
		OperatorName: uname,
		Module:       strings.TrimSpace(module),
		Action:       strings.TrimSpace(action),
		Target:       truncateRunes(target, 128),
		Detail:       truncateRunes(detail, 512),
		IP:           clientIP(c),
	}
	if err := db.Create(&log).Error; err != nil {
		fmt.Printf("oplog write failed: %v\n", err)
	}
}

func WriteOpLogUser(db *gorm.DB, c *gin.Context, user models.User, module, action, target, detail string) {
	if db == nil {
		return
	}
	name := user.DisplayName
	if name == "" {
		name = user.Username
	}
	log := models.OperationLog{
		OperatorID:   user.ID,
		OperatorName: name,
		Module:       module,
		Action:       action,
		Target:       truncateRunes(target, 128),
		Detail:       truncateRunes(detail, 512),
		IP:           clientIP(c),
	}
	_ = db.Create(&log).Error
}

func truncateRunes(s string, n int) string {
	rs := []rune(s)
	if len(rs) <= n {
		return s
	}
	return string(rs[:n])
}
