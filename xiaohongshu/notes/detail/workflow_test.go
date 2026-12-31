// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: xiaohongshu/notes/detail/workflow_test
// +----------------------------------------------------------------------
package detail

import (
	"encoding/json"
	"testing"
)

func TestDetailMetadata(t *testing.T) {
	wf := New()
	if wf.Name() != "xiaohongshu.notes.detail" {
		t.Fatalf("Name = %q", wf.Name())
	}
	if wf.Version() != "0.1.0" {
		t.Fatalf("Version = %q", wf.Version())
	}
	if !json.Valid(wf.InputSchema()) {
		t.Fatal("input schema is invalid")
	}
}

func TestDetailInputValidation(t *testing.T) {
	wf := New()
	for _, input := range []Input{
		{URL: "https://www.xiaohongshu.com/explore/abc"},
		{AccountID: "a"},
		{AccountID: "a", URL: "https://example.com/explore/abc"},
	} {
		got := input
		if err := wf.prepareInput(&got); err == nil {
			t.Fatalf("prepareInput(%+v) succeeded", input)
		}
	}
	input := Input{AccountID: "a", URL: "https://www.xiaohongshu.com/explore/abc"}
	if err := wf.prepareInput(&input); err != nil {
		t.Fatalf("prepareInput: %v", err)
	}
}

func TestDetailNoteID(t *testing.T) {
	if got := noteID("https://www.xiaohongshu.com/explore/6b2b98fb0000000026011cc2?xsec_token=x"); got != "6b2b98fb0000000026011cc2" {
		t.Fatalf("noteID = %q", got)
	}
	if got := noteID("https://www.xiaohongshu.com/discovery/item/abc"); got != "abc" {
		t.Fatalf("discovery noteID = %q", got)
	}
}
