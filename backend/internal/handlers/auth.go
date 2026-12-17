package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/meloser815/commission-site/internal/auth"
	"github.com/meloser815/commission-site/internal/models"
	"gorm.io/gorm"
)

type AuthHandler struct {
	DB          *gorm.DB
	JWTSecret   string
	ExpireHours int
}

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "请输入用户名和密码")
		return
	}
	var user models.User
	if err := h.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		Fail(c, http.StatusUnauthorized, "用户名或密码错误")
		return
	}
	if !auth.CheckPassword(user.PasswordHash, req.Password) {
		Fail(c, http.StatusUnauthorized, "用户名或密码错误")
		return
	}
	token, err := auth.SignToken(h.JWTSecret, h.ExpireHours, user.ID, user.Username, user.Role)
	if err != nil {
		Fail(c, http.StatusInternalServerError, "签发令牌失败")
		return
	}
	WriteOpLogUser(h.DB, c, user, "auth", "login", user.Username, "登录成功")
	menus, err := UserMenus(h.DB, user)
	if err != nil {
		menus = []string{}
	}
	OK(c, gin.H{
		"token": token,
		"user": gin.H{
			"id":           user.ID,
			"username":     user.Username,
			"display_name": user.DisplayName,
			"role":         user.Role,
			"menus":        menus,
		},
	})
}

func (h *AuthHandler) Me(c *gin.Context) {
	uid, _ := c.Get("user_id")
	var user models.User
	if err := h.DB.First(&user, uid).Error; err != nil {
		Fail(c, http.StatusUnauthorized, "用户不存在")
		return
	}
	OK(c, gin.H{
		"id":           user.ID,
		"username":     user.Username,
		"display_name": user.DisplayName,
		"role":         user.Role,
		"status":       user.Status,
		"created_at":   user.CreatedAt,
	})
}
