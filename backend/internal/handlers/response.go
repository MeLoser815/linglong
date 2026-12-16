package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": data})
}

func Fail(c *gin.Context, code int, msg string) {
	c.JSON(code, gin.H{"code": code, "message": msg})
}

func Page(c *gin.Context, list interface{}, total int64, page, pageSize int) {
	OK(c, gin.H{"list": list, "total": total, "page": page, "page_size": pageSize})
}
