package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/meloser815/commission-site/internal/auth"
	"github.com/meloser815/commission-site/internal/models"
	"gorm.io/gorm"
)

type ProfileHandler struct {
	DB *gorm.DB
}

func profilePayload(user models.User) gin.H {
	enabled := user.InviteCode != nil && strings.TrimSpace(*user.InviteCode) != ""
	payload := gin.H{
		"id":                  user.ID,
		"username":            user.Username,
		"display_name":        user.DisplayName,
		"role":                user.Role,
		"status":              user.Status,
		"invite_code_enabled": enabled,
		"created_at":          user.CreatedAt,
	}
	if enabled {
		payload["invite_code"] = *user.InviteCode
	} else {
		payload["invite_code"] = nil
	}
	return payload
}

func (h *ProfileHandler) payloadWithMenus(user models.User) gin.H {
	payload := profilePayload(user)
	menus, err := UserMenus(h.DB, user)
	if err != nil {
		menus = []string{}
	}
	payload["menus"] = menus
	return payload
}

func (h *ProfileHandler) Me(c *gin.Context) {
	uid, _ := c.Get("user_id")
	var user models.User
	if err := h.DB.First(&user, uid).Error; err != nil {
		Fail(c, http.StatusUnauthorized, "用户不存在")
		return
	}
	OK(c, h.payloadWithMenus(user))
}

type updateProfileReq struct {
	DisplayName string `json:"display_name" binding:"required"`
}

func (h *ProfileHandler) Update(c *gin.Context) {
	var req updateProfileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "请填写显示名")
		return
	}
	name := strings.TrimSpace(req.DisplayName)
	if name == "" || len([]rune(name)) > 64 {
		Fail(c, http.StatusBadRequest, "显示名不能为空且不超过 64 字")
		return
	}
	uid, _ := c.Get("user_id")
	var user models.User
	if err := h.DB.First(&user, uid).Error; err != nil {
		Fail(c, http.StatusUnauthorized, "用户不存在")
		return
	}
	old := user.DisplayName
	if err := h.DB.Model(&user).Update("display_name", name).Error; err != nil {
		Fail(c, http.StatusInternalServerError, "更新失败")
		return
	}
	user.DisplayName = name
	WriteOpLog(h.DB, c, "profile", "update", user.Username, "显示名: "+old+" → "+name)
	OK(c, h.payloadWithMenus(user))
}

type changePasswordReq struct {
	OldPassword     string `json:"old_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required"`
	ConfirmPassword string `json:"confirm_password" binding:"required"`
}

func (h *ProfileHandler) ChangePassword(c *gin.Context) {
	var req changePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "请填写完整密码信息")
		return
	}
	if len(req.NewPassword) < 6 {
		Fail(c, http.StatusBadRequest, "新密码至少 6 位")
		return
	}
	if req.NewPassword != req.ConfirmPassword {
		Fail(c, http.StatusBadRequest, "两次输入的新密码不一致")
		return
	}
	uid, _ := c.Get("user_id")
	var user models.User
	if err := h.DB.First(&user, uid).Error; err != nil {
		Fail(c, http.StatusUnauthorized, "用户不存在")
		return
	}
	if !auth.CheckPassword(user.PasswordHash, req.OldPassword) {
		Fail(c, http.StatusBadRequest, "旧密码不正确")
		return
	}
	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		Fail(c, http.StatusInternalServerError, "密码加密失败")
		return
	}
	if err := h.DB.Model(&user).Update("password_hash", hash).Error; err != nil {
		Fail(c, http.StatusInternalServerError, "修改密码失败")
		return
	}
	WriteOpLog(h.DB, c, "profile", "change_password", user.Username, "修改登录密码")
	OK(c, gin.H{"ok": true, "updated_at": time.Now()})
}

type updateInviteReq struct {
	Enabled    *bool   `json:"enabled" binding:"required"`
	InviteCode *string `json:"invite_code"`
}

func (h *ProfileHandler) UpdateInviteCode(c *gin.Context) {
	var req updateInviteReq
	if err := c.ShouldBindJSON(&req); err != nil || req.Enabled == nil {
		Fail(c, http.StatusBadRequest, "请指定是否开启邀请码")
		return
	}
	uid, _ := c.Get("user_id")
	var user models.User
	if err := h.DB.First(&user, uid).Error; err != nil {
		Fail(c, http.StatusUnauthorized, "用户不存在")
		return
	}

	if !*req.Enabled {
		if err := h.DB.Model(&user).Update("invite_code", nil).Error; err != nil {
			Fail(c, http.StatusInternalServerError, "关闭邀请码失败")
			return
		}
		user.InviteCode = nil
		WriteOpLog(h.DB, c, "profile", "invite_disable", user.Username, "关闭邀请码")
		OK(c, h.payloadWithMenus(user))
		return
	}

	if req.InviteCode == nil {
		Fail(c, http.StatusBadRequest, "请填写邀请码")
		return
	}
	code := normalizeInviteCode(*req.InviteCode)
	if !validInviteCode(code) {
		Fail(c, http.StatusBadRequest, "邀请码需为 4–20 位字母或数字")
		return
	}

	var clash int64
	q := h.DB.Model(&models.User{}).Where("invite_code = ?", code)
	q = q.Where("id <> ?", user.ID)
	q.Count(&clash)
	if clash > 0 {
		Fail(c, http.StatusBadRequest, "邀请码已被占用，请换一个")
		return
	}

	wasEnabled := user.InviteCode != nil && strings.TrimSpace(*user.InviteCode) != ""
	if err := h.DB.Model(&user).Update("invite_code", code).Error; err != nil {
		Fail(c, http.StatusInternalServerError, "保存邀请码失败")
		return
	}
	user.InviteCode = &code
	action := "invite_enable"
	detail := "开启邀请码"
	if wasEnabled {
		action = "invite_change"
		detail = "更改邀请码"
	}
	WriteOpLog(h.DB, c, "profile", action, user.Username, detail)
	OK(c, h.payloadWithMenus(user))
}
