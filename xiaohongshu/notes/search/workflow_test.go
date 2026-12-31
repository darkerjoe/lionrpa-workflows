// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: xiaohongshu/notes/search/workflow_test
// +----------------------------------------------------------------------
package search

import (
	"encoding/json"
	"net/url"
	"testing"
)

func TestSearchMetadata(t *testing.T) {
	wf := New()
	if wf.Name() != "xiaohongshu.notes.search" {
		t.Fatalf("Name = %q", wf.Name())
	}
	if wf.Version() != "0.1.0" {
		t.Fatalf("Version = %q", wf.Version())
	}
	if !json.Valid(wf.InputSchema()) {
		t.Fatal("input schema is invalid")
	}
}

func TestSearchInputValidation(t *testing.T) {
	wf := New()
	for _, input := range []Input{
		{Keyword: "电池"},
		{AccountID: "a"},
		{AccountID: "a", Keyword: "电池", MaxItems: 101},
	} {
		got := input
		if err := wf.prepareInput(&got); err == nil {
			t.Fatalf("prepareInput(%+v) succeeded", input)
		}
	}
	input := Input{AccountID: "a", Keyword: "电池"}
	if err := wf.prepareInput(&input); err != nil {
		t.Fatalf("prepareInput: %v", err)
	}
	if input.MaxItems != wf.opts.DefaultMaxItems {
		t.Fatalf("MaxItems = %d", input.MaxItems)
	}
}

func TestSearchURLEscapesKeyword(t *testing.T) {
	wf := New()
	raw, err := wf.searchURL("电动车 电池")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Query().Get("keyword") != "电动车 电池" {
		t.Fatalf("keyword = %q", parsed.Query().Get("keyword"))
	}
	if parsed.Query().Get("source") != "web_search_result_notes" {
		t.Fatalf("source = %q", parsed.Query().Get("source"))
	}
}
