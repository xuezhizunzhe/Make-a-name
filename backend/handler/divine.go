package handler

import (
	"net/http"

	"makeaname/middleware"
	"makeaname/model"
	"makeaname/service"

	"github.com/gin-gonic/gin"
)

type divineReq struct {
	SurnameA     string `json:"surname_a"`
	NameA        string `json:"name_a"`
	SurnameB     string `json:"surname_b"`
	NameB        string `json:"name_b"`
	Answers      []uint `json:"answers"`
	ChildSurname string `json:"child_surname"`
}

// Divine 核心接口：提交姓名+答案 → 返回档位/名字/解读。reroll 复用此 handler。
func (h *Handler) Divine(c *gin.Context) {
	var req divineReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 1, "msg": "参数错误"})
		return
	}
	if req.SurnameA == "" || req.SurnameB == "" {
		c.JSON(http.StatusOK, gin.H{"code": 1, "msg": "请填写双方姓名"})
		return
	}

	res, err := h.Engine.Divine(service.DivineInput{
		SurnameA:     req.SurnameA,
		NameA:        req.NameA,
		SurnameB:     req.SurnameB,
		NameB:        req.NameB,
		OptionIDs:    req.Answers,
		ChildSurname: req.ChildSurname,
	})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 1, "msg": "测算失败：" + err.Error()})
		return
	}

	// 落库 + 热门计数（失败不阻断主流程）
	_ = h.Store.SaveRecord(&model.ResultRecord{
		UserID:          middleware.UserID(c),
		SurnameA:        req.SurnameA,
		NameA:           req.NameA,
		SurnameB:        req.SurnameB,
		NameB:           req.NameB,
		AnswerOptionIDs: joinUint(req.Answers),
		MatchScore:      res.MatchScore,
		TierID:          res.Tier.ID,
		ChildName:       res.ChildName,
		ResultStyle:     res.Style,
	})
	h.Store.IncrDraw(res.ChildName)

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{
		"tier":           gin.H{"label": res.Tier.Label, "emoji": res.Tier.Emoji},
		"child_name":     res.ChildName,
		"style":          res.Style,
		"interpretation": res.Interpretation,
		"match_score":    res.MatchScore,
	}})
}

// History 用户历史测算记录。
func (h *Handler) History(c *gin.Context) {
	rs, err := h.Store.History(middleware.UserID(c), 50)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 1, "msg": "服务异常"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": rs})
}
