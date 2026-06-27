package handler

import (
	"net/http"

	"makeaname/auth"

	"github.com/gin-gonic/gin"
)

type loginReq struct {
	Code string `json:"code"`
}

// Login 用 wx.login 的 code 换 openid，取/建用户，签发 token。
func (h *Handler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil || req.Code == "" {
		c.JSON(http.StatusOK, gin.H{"code": 1, "msg": "参数错误"})
		return
	}
	openID, err := h.Wechat.Code2OpenID(req.Code)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 1, "msg": "登录失败"})
		return
	}
	u, err := h.Store.GetOrCreateUser(openID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 1, "msg": "服务异常"})
		return
	}
	token := auth.Generate(u.ID, h.Cfg.TokenSecret)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"token": token}})
}
