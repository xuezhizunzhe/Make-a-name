package config

import (
	"bufio"
	"os"
	"strings"
)

// Config 应用配置，从环境变量读取（可由 .env 文件提供），带本地默认值。
type Config struct {
	Port        string
	MySQLDSN    string
	RedisAddr   string
	RedisPass   string
	WxAppID     string
	WxSecret    string
	TokenSecret string

	// 火山豆包大模型（造库脚本 / 运行时增强用）
	ArkAPIKey  string
	ArkModel   string
	ArkBaseURL string
}

// Load 读取配置。先尝试加载 .env 文件，再读环境变量。
func Load() *Config {
	loadDotEnv(".env")
	return &Config{
		Port:        env("PORT", "8090"),
		MySQLDSN:    env("MYSQL_DSN", "root:1234@tcp(127.0.0.1:3306)/make_a_name?charset=utf8mb4&parseTime=True&loc=Local"),
		RedisAddr:   env("REDIS_ADDR", "127.0.0.1:6379"),
		RedisPass:   env("REDIS_PASS", ""),
		WxAppID:     env("WX_APPID", ""),
		WxSecret:    env("WX_SECRET", ""),
		TokenSecret: env("TOKEN_SECRET", "dev-secret-change-me"),

		ArkAPIKey:  env("ARK_API_KEY", ""),
		ArkModel:   env("ARK_MODEL", "doubao-1-5-pro-32k-250115"),
		ArkBaseURL: env("ARK_BASE_URL", "https://ark.cn-beijing.volces.com/api/v3"),
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// loadDotEnv 读取 .env 文件，把其中的键值写入进程环境（已存在的环境变量优先，不覆盖）。
// 文件不存在则静默跳过。
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		kv := strings.SplitN(line, "=", 2)
		if len(kv) != 2 {
			continue
		}
		k := strings.TrimSpace(kv[0])
		v := strings.TrimSpace(kv[1])
		if k != "" && os.Getenv(k) == "" {
			_ = os.Setenv(k, v)
		}
	}
}
