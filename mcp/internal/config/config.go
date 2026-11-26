// Package config는 환경 변수에서 서비스 설정을 읽는다.
package config

import (
	"errors"
	"strings"
)

type Config struct {
	SiteURL   string // orlu 공개 주소. 링크와 인증 서버 주소에 쓴다.
	APIURL    string // orlu API 호출 주소. Railway 내부 주소를 쓸 수 있다.
	PublicURL string // MCP 서버 자신의 공개 주소.
	Port      string
}

func Load(getenv func(string) string) (Config, error) {
	trim := func(k string) string { return strings.TrimRight(strings.TrimSpace(getenv(k)), "/") }
	cfg := Config{
		SiteURL:   trim("ORLU_SITE_URL"),
		APIURL:    trim("ORLU_API_URL"),
		PublicURL: trim("MCP_PUBLIC_URL"),
		Port:      strings.TrimSpace(getenv("PORT")),
	}
	if cfg.SiteURL == "" {
		return Config{}, errors.New("ORLU_SITE_URL is required")
	}
	if cfg.PublicURL == "" {
		return Config{}, errors.New("MCP_PUBLIC_URL is required")
	}
	if cfg.APIURL == "" {
		cfg.APIURL = cfg.SiteURL
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	return cfg, nil
}
