package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Questions 下发题库。?scope=full 返回全部（基础+深度），否则仅基础题。
// 注意：选项赋分字段已在 model 层 json:"-"，不会下发前端。
func (h *Handler) Questions(c *gin.Context) {
	onlyBasic := c.Query("scope") != "full"
	qs, err := h.Store.ListQuestions(onlyBasic)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 1, "msg": "服务异常"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": qs})
}
