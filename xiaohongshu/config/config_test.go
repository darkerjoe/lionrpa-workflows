// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: xiaohongshu/config/config_test
// +----------------------------------------------------------------------
package config

import (
	"path/filepath"
	"testing"
)

func TestLoadExample(t *testing.T) {
	path := filepath.Join("..", "configs", "xiaohongshu.example.json")
	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	if cfg.Crawl.NotesURL == "" || cfg.Publish.PublishURL == "" {
		t.Fatalf("config = %+v", cfg)
	}
	if _, err := cfg.CrawlWorkflow(); err != nil {
		t.Fatalf("CrawlWorkflow: %v", err)
	}
	if _, err := cfg.PublishWorkflow(); err != nil {
		t.Fatalf("PublishWorkflow: %v", err)
	}
	if _, err := cfg.SearchWorkflow(); err != nil {
		t.Fatalf("SearchWorkflow: %v", err)
	}
	if _, err := cfg.CommentsWorkflow(); err != nil {
		t.Fatalf("CommentsWorkflow: %v", err)
	}
	if _, err := cfg.DetailWorkflow(); err != nil {
		t.Fatalf("DetailWorkflow: %v", err)
	}
}
