package config

import "os"

// Config 应用配置，全部从环境变量读取，带本地默认值便于联调。
type Config struct {
	Port        string // 服务端口
	MySQLDSN    string // MySQL 连接串
	RedisAddr   string // Redis 地址
	RedisPass   string // Redis 密码
	WxAppID     string // 微信小程序 AppID（空则走 dev 模式）
	WxSecret    string // 微信小程序 Secret
	TokenSecret string // 签发 token 的 HMAC 密钥

	// 大模型（运行时增强/离线造库用，当前占位，后续补值）
	LLMAPIKey  string // 大模型 API Key
	LLMBaseURL string // 接口地址，如 https://api.deepseek.com
	LLMModel   string // 模型名，如 deepseek-chat
}

// Load 读取配置。
func Load() *Config {
	return &Config{
		Port:        env("PORT", "8090"),
		MySQLDSN:    env("MYSQL_DSN", "root:1234@tcp(127.0.0.1:3306)/make_a_name?charset=utf8mb4&parseTime=True&loc=Local"),
		RedisAddr:   env("REDIS_ADDR", "127.0.0.1:6379"),
		RedisPass:   env("REDIS_PASS", ""),
		WxAppID:     env("WX_APPID", ""),
		WxSecret:    env("WX_SECRET", ""),
		TokenSecret: env("TOKEN_SECRET", "dev-secret-change-me"),

		LLMAPIKey:  env("LLM_API_KEY", ""),
		LLMBaseURL: env("LLM_BASE_URL", ""),
		LLMModel:   env("LLM_MODEL", ""),
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
