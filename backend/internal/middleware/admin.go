package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// AdminOnly 要求 JWT 角色为 admin
func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := c.Get("role")
		if role != "admin" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": http.StatusForbidden, "message": "需要管理员权限"})
			return
		}
		c.Next()
	}
}
