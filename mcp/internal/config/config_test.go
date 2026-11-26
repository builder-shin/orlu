package config

import "testing"

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadRequiresSiteAndPublicURL(t *testing.T) {
	if _, err := Load(env(map[string]string{"MCP_PUBLIC_URL": "https://mcp.test"})); err == nil {
		t.Fatal("expected error without ORLU_SITE_URL")
	}
	if _, err := Load(env(map[string]string{"ORLU_SITE_URL": "https://orlu.test"})); err == nil {
		t.Fatal("expected error without MCP_PUBLIC_URL")
	}
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(env(map[string]string{
		"ORLU_SITE_URL":  "https://a.com/",
		"MCP_PUBLIC_URL": "https://mcp.a.com/",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SiteURL != "https://a.com" || cfg.PublicURL != "https://mcp.a.com" {
		t.Fatalf("trailing slash not trimmed: %+v", cfg)
	}
	if cfg.APIURL != "https://a.com" {
		t.Fatalf("APIURL should default to SiteURL, got %q", cfg.APIURL)
	}
	if cfg.Port != "8080" {
		t.Fatalf("Port default = %q", cfg.Port)
	}
}

func TestLoadAPIURLOverride(t *testing.T) {
	cfg, err := Load(env(map[string]string{
		"ORLU_SITE_URL":  "https://a.com",
		"MCP_PUBLIC_URL": "https://mcp.a.com",
		"ORLU_API_URL":   "http://platform.internal:8065/",
		"PORT":           "9000",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIURL != "http://platform.internal:8065" || cfg.Port != "9000" {
		t.Fatalf("got %+v", cfg)
	}
}
