// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: xiaohongshu/notes/publish/workflow_test
// +----------------------------------------------------------------------
package publish

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestPublishMetadata(t *testing.T) {
	wf := New()
	if wf.Name() != "xiaohongshu.notes.publish" {
		t.Fatalf("Name = %q", wf.Name())
	}
	if wf.Version() != "0.1.0" {
		t.Fatalf("Version = %q", wf.Version())
	}
	if !json.Valid(wf.InputSchema()) {
		t.Fatal("input schema is invalid")
	}
}

func TestPublishInputValidation(t *testing.T) {
	dir := t.TempDir()
	video := filepath.Join(dir, "video.mp4")
	if err := os.WriteFile(video, []byte("video"), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []Input{
		{Video: video, Title: "标题"},
		{AccountID: "a", Video: video},
		{AccountID: "a", Video: filepath.Join(dir, "missing.mp4"), Title: "标题"},
		{AccountID: "a", Video: video, Title: "123456789012345678901"},
	}
	for _, input := range cases {
		if _, err := prepareInput(&input); err == nil {
			t.Fatalf("prepareInput(%+v) succeeded, want error", input)
		}
	}
}

func TestBuildBody(t *testing.T) {
	if got := buildBody("描述", []string{"话题", "第二个"}); got != "描述\n#话题 #第二个" {
		t.Fatalf("buildBody = %q", got)
	}
	if got := buildBody("", []string{"话题"}); got != "#话题" {
		t.Fatalf("buildBody = %q", got)
	}
	if got := buildBody("描述", nil); got != "描述" {
		t.Fatalf("buildBody = %q", got)
	}
}

func TestPublishPrepareNormalizesTopics(t *testing.T) {
	dir := t.TempDir()
	video := filepath.Join(dir, "video.mp4")
	if err := os.WriteFile(video, []byte("video"), 0o600); err != nil {
		t.Fatal(err)
	}
	input := Input{
		AccountID: "a",
		Video:     video,
		Title:     "标题",
		Topics:    []string{"#话题", " 话题 ", "", "另一个"},
	}
	topics, err := prepareInput(&input)
	if err != nil {
		t.Fatalf("prepareInput: %v", err)
	}
	if len(topics) != 2 || topics[0] != "话题" || topics[1] != "另一个" {
		t.Fatalf("topics = %#v", topics)
	}
}
