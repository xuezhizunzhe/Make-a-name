// Package middleware 提供 Gin 中间件。
package middleware

import (
	"net/http"
	"strings"

	"makeaname/auth"

	"github.com/gin-gonic/gin"
)

// Auth 校验 Authorization: Bearer <token>，通过则注入 userID。
func Auth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 1, "msg": "未登录"})
			return
		}
		uid, err := auth.Parse(token, secret)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 1, "msg": "登录失效"})
			return
		}
		c.Set("userID", uid)
		c.Next()
	}
}

// UserID 从上下文取当前用户 id。
func UserID(c *gin.Context) uint {
	v, _ := c.Get("userID")
	id, _ := v.(uint)
	return id
}
