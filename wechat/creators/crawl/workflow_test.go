// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/creators/crawl/workflow_test
// +----------------------------------------------------------------------
package crawl

import (
	"context"
	"encoding/json"
	"testing"
)

func TestCreatorCrawlMetadata(t *testing.T) {
	wf := New(nil)
	if wf.Name() != "wechat.creators.crawl" {
		t.Fatalf("Name = %q", wf.Name())
	}
	if wf.Version() != "0.2.0" {
		t.Fatalf("Version = %q", wf.Version())
	}
	if wf.Description() == "" || !json.Valid(wf.InputSchema()) {
		t.Fatal("description or input schema is invalid")
	}
	if wf.Maturity() == "" {
		t.Fatal("maturity is empty")
	}
	if wf.Risk().Level == "" || len(wf.Risk().Capabilities) == 0 {
		t.Fatalf("risk = %#v", wf.Risk())
	}
}

func TestCreatorCrawlDelegatesValidation(t *testing.T) {
	wf := New(nil)
	result, err := wf.Run(context.Background(), nil, json.RawMessage(`{}`))
	if err == nil {
		t.Fatal("invalid input did not return an error")
	}
	if result.Status != "failed" {
		t.Fatalf("status = %q", result.Status)
	}
}
