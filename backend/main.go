package main

import (
	"log"

	"makeaname/config"
	"makeaname/handler"
	"makeaname/router"
	"makeaname/seed"
	"makeaname/service"
	"makeaname/store"
	"makeaname/wechat"
)

func main() {
	cfg := config.Load()

	s, err := store.New(cfg.MySQLDSN)
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}

	// 首次启动写入种子数据（幂等）
	if err := seed.Run(s); err != nil {
		log.Printf("种子数据写入警告: %v", err)
	}

	eng := service.NewEngine(s)
	wx := wechat.New(cfg.WxAppID, cfg.WxSecret)
	h := handler.New(cfg, s, eng, wx)

	r := router.Setup(h)
	log.Printf("服务启动于 :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
