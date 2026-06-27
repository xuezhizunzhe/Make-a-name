// Package handler 处理 HTTP 请求：参数校验、调 service、返回 JSON。
package handler

import (
	"strconv"
	"strings"

	"makeaname/config"
	"makeaname/service"
	"makeaname/store"
	"makeaname/wechat"
)

// Handler 依赖容器。
type Handler struct {
	Cfg    *config.Config
	Store  *store.Store
	Engine *service.Engine
	Wechat *wechat.Client
}

// New 构造 handler。
func New(cfg *config.Config, s *store.Store, e *service.Engine, w *wechat.Client) *Handler {
	return &Handler{Cfg: cfg, Store: s, Engine: e, Wechat: w}
}

// joinUint 把选项 id 列表拼成逗号串，便于落库。
func joinUint(ids []uint) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.FormatUint(uint64(id), 10)
	}
	return strings.Join(parts, ",")
}
