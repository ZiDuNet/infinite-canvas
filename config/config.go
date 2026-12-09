package config

import (
	"crypto/rand"
	"encoding/base64"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	Port                string `env:"PORT" envDefault:"8080"`
	AdminUsername       string `env:"ADMIN_USERNAME" envDefault:"admin"`
	AdminPassword       string `env:"ADMIN_PASSWORD" envDefault:"infinite-canvas"`
	JWTSecret           string `env:"JWT_SECRET" envDefault:"infinite-canvas"`
	JWTExpireHours      int    `env:"JWT_EXPIRE_HOURS" envDefault:"168"`
	AuthMode            string `env:"AUTH_MODE" envDefault:"local"`
	NewAPIBaseURL       string `env:"NEW_API_BASE_URL" envDefault:"https://aiapi2.leefun.top"`
	// 登录页「去主站注册」的跳转地址，随公开设置下发，改完重启即生效。
	SignupURL string `env:"SIGNUP_URL" envDefault:"https://aiapi.leefun.top/sign-up"`
	// EmbedAllowedOrigins 是允许向画布 postMessage 注入会话的来源白名单，
	// 逗号分隔。留空表示不限制（仅建议在完全受控的内网环境使用）。
	EmbedAllowedOrigins string `env:"EMBED_ALLOWED_ORIGINS" envDefault:"https://aiapi.leefun.top,https://huabu.leefun.top"`
	StorageDriver       string `env:"STORAGE_DRIVER" envDefault:"sqlite"`
	DatabaseDSN         string `env:"DATABASE_DSN" envDefault:"data/infinite-canvas.db"`
	LinuxDoAuthorizeURL string `env:"LINUX_DO_AUTHORIZE_URL" envDefault:"https://connect.linux.do/oauth2/authorize"`
	LinuxDoTokenURL     string `env:"LINUX_DO_TOKEN_URL" envDefault:"https://connect.linux.do/oauth2/token"`
	LinuxDoUserInfoURL  string `env:"LINUX_DO_USERINFO_URL" envDefault:"https://connect.linux.do/api/user"`
	AILogDir            string `env:"AI_LOG_DIR" envDefault:"data/logs/ai-calls"`
}

var Cfg Config

// 鉴权模式取值。默认 local，保留原有的本地用户名密码登录。
const (
	AuthModeLocal  = "local"
	AuthModeNewAPI = "newapi"
	AuthModeEmbed  = "embed"
)

func Load() error {
	_ = godotenv.Load()
	if err := env.Parse(&Cfg); err != nil {
		return err
	}
	normalizeAuthMode()
	normalizeDockerSQLiteDSN("/app/data")
	if strings.TrimSpace(Cfg.JWTSecret) == "" || Cfg.JWTSecret == "infinite-canvas" {
		secret, err := randomSecret()
		if err != nil {
			return err
		}
		Cfg.JWTSecret = secret
	}
	return nil
}

// normalizeAuthMode 把 AUTH_MODE 归一化为小写并校验取值，非法值回退 local 并打印告警。
func normalizeAuthMode() {
	mode := strings.ToLower(strings.TrimSpace(Cfg.AuthMode))
	switch mode {
	case AuthModeLocal, AuthModeNewAPI, AuthModeEmbed:
		Cfg.AuthMode = mode
	default:
		log.Printf("WARNING: unknown AUTH_MODE %q, falling back to %q", Cfg.AuthMode, AuthModeLocal)
		Cfg.AuthMode = AuthModeLocal
	}
	Cfg.NewAPIBaseURL = strings.TrimRight(strings.TrimSpace(Cfg.NewAPIBaseURL), "/")
}

// UsesUpstreamAuth 表示登录是否由 new-api 承担（newapi、embed 两种模式）。
func UsesUpstreamAuth() bool {
	return Cfg.AuthMode == AuthModeNewAPI || Cfg.AuthMode == AuthModeEmbed
}

func normalizeDockerSQLiteDSN(appDataDir string) {
	driver := strings.ToLower(strings.TrimSpace(Cfg.StorageDriver))
	if driver != "" && driver != "sqlite" {
		return
	}
	dsn := strings.TrimSpace(Cfg.DatabaseDSN)
	if dsn == "" || dsn == ":memory:" || strings.HasPrefix(dsn, "file:") {
		return
	}
	pathPart, suffix := dsn, ""
	if index := strings.Index(dsn, "?"); index >= 0 {
		pathPart = dsn[:index]
		suffix = dsn[index:]
	}
	if filepath.IsAbs(pathPart) {
		return
	}
	slashPath := filepath.ToSlash(pathPart)
	if slashPath != "data" && !strings.HasPrefix(slashPath, "data/") {
		return
	}
	if _, err := os.Stat(appDataDir); err != nil {
		return
	}
	Cfg.DatabaseDSN = filepath.Join(filepath.Dir(appDataDir), filepath.FromSlash(slashPath)) + suffix
}

func randomSecret() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}
