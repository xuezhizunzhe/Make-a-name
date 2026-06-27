package handler

import (
	"net/http"

	"makeaname/model"

	"github.com/gin-gonic/gin"
)

// Questions 下发题库。默认从题库随机抽 5 道（每次不同）；?scope=full 返回全部（调试用）。
// 注意：选项赋分字段已在 model 层 json:"-"，不会下发前端。
func (h *Handler) Questions(c *gin.Context) {
	var (
		qs  []model.Question
		err error
	)
	if c.Query("scope") == "full" {
		qs, err = h.Store.ListQuestions(false)
	} else {
		qs, err = h.Store.RandomQuestions(10)
	}
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 1, "msg": "服务异常"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": qs})
}
