package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type LearningConfig struct {
	DataDir    string `yaml:"data_dir"`
	AllowLive  bool   `yaml:"allow_live"`
	AppURL     string `yaml:"app_url"`
	AdminToken string `yaml:"-"`
}

func LearningSettings(cfg *Config) (LearningConfig, error) {
	settings := cfg.Learning
	if settings.DataDir == "" {
		settings.DataDir = "data"
	}
	if value := os.Getenv("GOSLING_DATA_DIR"); value != "" {
		settings.DataDir = value
	}
	if value := os.Getenv("GOSLING_ALLOW_LIVE"); value != "" {
		enabled, err := strconv.ParseBool(value)
		if err != nil {
			return settings, fmt.Errorf("GOSLING_ALLOW_LIVE must be a boolean")
		}
		settings.AllowLive = enabled
	}
	settings.AdminToken = os.Getenv("GOSLING_ADMIN_TOKEN")
	if settings.AdminToken != "" && len(settings.AdminToken) < 16 {
		return settings, fmt.Errorf("GOSLING_ADMIN_TOKEN must have at least 16 characters")
	}
	host := ServerHost(cfg)
	ip := net.ParseIP(host)
	local := host == "localhost" || (ip != nil && ip.IsLoopback())
	if settings.AllowLive && !local && settings.AdminToken == "" {
		return settings, fmt.Errorf("non-loopback live mode requires GOSLING_ADMIN_TOKEN")
	}
	if value := os.Getenv("GOSLING_APP_URL"); value != "" {
		settings.AppURL = value
	}
	if settings.AppURL == "" {
		port := cfg.Server.Port
		if port == "" {
			port = "8080"
		}
		settings.AppURL = "http://" + net.JoinHostPort("127.0.0.1", port)
	}
	u, err := url.Parse(settings.AppURL)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || strings.Trim(u.Path, "/") != "" || (u.Scheme != "http" && u.Scheme != "https") {
		return settings, fmt.Errorf("GOSLING_APP_URL must be an absolute HTTP origin")
	}
	return settings, nil
}

func ServerHost(cfg *Config) string {
	if host := os.Getenv("HOST"); host != "" {
		return host
	}
	if cfg.Server.Host != "" {
		return cfg.Server.Host
	}
	return "127.0.0.1"
}
