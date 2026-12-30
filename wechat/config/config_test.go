// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/config/config_test
// +----------------------------------------------------------------------
package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/lionrpa-workflows/wechat/config"
)

func TestLoadDefaultsAndOverrides(t *testing.T) {
	cfg, err := config.Load([]byte(`{}`))
	if err != nil {
		t.Fatalf("Load defaults: %v", err)
	}
	defaults := config.Default()
	if cfg.Publish.HomeURL != defaults.Publish.HomeURL || cfg.Crawl.DefaultMaxItems != 20 || cfg.Login.LoginWait.Std() != 2*time.Minute {
		t.Fatalf("defaults not applied: %+v", cfg)
	}

	cfg, err = config.Load([]byte(`{
	  "publish": {"home_url": "https://example.test/publish", "login_wait": "45s"},
	  "crawl": {"default_max_items": 5, "max_allowed_items": 10},
	  "login": {"login_wait": "1m"}
	}`))
	if err != nil {
		t.Fatalf("Load overrides: %v", err)
	}
	if cfg.PublishOptions().HomeURL != "https://example.test/publish" || cfg.PublishOptions().LoginWait != 45*time.Second {
		t.Fatalf("publish options = %+v", cfg.PublishOptions())
	}
	if cfg.CrawlOptions().DefaultMaxItems != 5 || cfg.CrawlOptions().MaxAllowedItems != 10 {
		t.Fatalf("crawl options = %+v", cfg.CrawlOptions())
	}
	if cfg.LoginOptions().LoginWait != time.Minute {
		t.Fatalf("login options = %+v", cfg.LoginOptions())
	}
}

func TestLoadExampleAndWorkflowBuilders(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "configs", "wechat.example.json"))
	if err != nil {
		t.Fatalf("read example: %v", err)
	}
	cfg, err := config.Load(data)
	if err != nil {
		t.Fatalf("load example: %v", err)
	}
	if _, err := cfg.PublishWorkflow(); err != nil {
		t.Fatalf("PublishWorkflow: %v", err)
	}
	if _, err := cfg.CrawlWorkflow(); err != nil {
		t.Fatalf("CrawlWorkflow: %v", err)
	}
	if _, err := cfg.LoginWorkflow(); err != nil {
		t.Fatalf("LoginWorkflow: %v", err)
	}
	if _, err := cfg.LeadersWorkflow(); err != nil {
		t.Fatalf("LeadersWorkflow: %v", err)
	}
	if _, err := cfg.LeaderProductsWorkflow(); err != nil {
		t.Fatalf("LeaderProductsWorkflow: %v", err)
	}
	if _, err := cfg.MerchantsWorkflow(); err != nil {
		t.Fatalf("MerchantsWorkflow: %v", err)
	}
	if _, err := cfg.AccountsWorkflow(); err != nil {
		t.Fatalf("AccountsWorkflow: %v", err)
	}
	if _, err := cfg.SelectAccountWorkflow(); err != nil {
		t.Fatalf("SelectAccountWorkflow: %v", err)
	}
	if _, err := cfg.StoreLoginWorkflow(); err != nil {
		t.Fatalf("StoreLoginWorkflow: %v", err)
	}

	path := filepath.Join(t.TempDir(), "wechat.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	if _, err := config.LoadFile(path); err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
}

func TestLoadRejectsInvalidConfig(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"invalid json", `{`},
		{"unknown field", `{"publish":{"unknown":true}}`},
		{"invalid duration", `{"publish":{"login_wait":"bad"}}`},
		{"negative duration", `{"login":{"login_wait":"-1s"}}`},
		{"empty url", `{"login":{"home_url":""}}`},
		{"empty button selector", `{"publish":{"button_selector":""}}`},
		{"empty crawl attribute", `{"crawl":{"platform_id_attribute":""}}`},
		{"crawl item limit", `{"crawl":{"default_max_items":20,"max_allowed_items":10}}`},
		{"store channel", `{"store":{"channel":""}}`},
		{"store leader tab", `{"store":{"leaders":{"period_tab_label":""}}}`},
		{"store product limit", `{"store":{"leader_products":{"default_max_items":500,"max_allowed_items":100}}}`},
		{"store product pages", `{"store":{"leader_products":{"max_pages":0}}}`},
		{"store accounts path", `{"store":{"accounts":{"switch_list_path":""}}}`},
		{"store cookie ttl", `{"store":{"cookie_persist_ttl":"0s"}}`},
		{"trailing value", `{} {}`},
	}
	for _, tc := range cases {
		if _, err := config.Load([]byte(tc.body)); err == nil {
			t.Fatalf("%s: Load succeeded", tc.name)
		}
	}
	if _, err := config.LoadFile(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Fatal("LoadFile missing succeeded")
	}
}

func TestLoadAcceptsUTF8BOM(t *testing.T) {
	data := append([]byte{0xEF, 0xBB, 0xBF}, []byte(`{}`)...)
	if _, err := config.Load(data); err != nil {
		t.Fatalf("Load with UTF-8 BOM: %v", err)
	}
}

func TestPartialSectionKeepsDefaults(t *testing.T) {
	cfg, err := config.Load([]byte(`{"crawl":{"content_url":"https://example.test/list"}}`))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	got := cfg.CrawlOptions()
	if got.ContentURL != "https://example.test/list" || got.TitleSelector != "[data-video-title]" {
		t.Fatalf("crawl options = %+v", got)
	}
	if !strings.Contains(got.ContentURL, "example.test") {
		t.Fatalf("unexpected content url %q", got.ContentURL)
	}
}
