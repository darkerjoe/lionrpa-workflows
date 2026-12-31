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
	"time"
)

func TestPublishMetadata(t *testing.T) {
	wf := New()
	if wf.Name() != "xiaohongshu.notes.publish" {
		t.Fatalf("Name = %q", wf.Name())
	}
	if wf.Version() != "0.2.0" {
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
	image := filepath.Join(dir, "image.jpg")
	if err := os.WriteFile(image, []byte("image"), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []Input{
		{Video: video, Title: "标题"},
		{AccountID: "a", Video: video},
		{AccountID: "a", Video: filepath.Join(dir, "missing.mp4"), Title: "标题"},
		{AccountID: "a", Video: video, Title: "123456789012345678901"},
		{AccountID: "a", Video: video, Images: []string{image}, Title: "标题"},
		{AccountID: "a", Title: "标题"},
		{AccountID: "a", Images: []string{filepath.Join(dir, "missing.jpg")}, Title: "标题"},
		{AccountID: "a", Images: []string{image, image}, Title: "标题", DryRun: true},
		{AccountID: "a", Images: []string{image}, Title: "标题", Cover: image},
		{AccountID: "a", Video: video, Title: "标题", Cover: filepath.Join(dir, "missing-cover.jpg")},
	}
	for _, input := range cases {
		if _, _, err := prepareInput(&input, 1); err == nil {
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
	topics, mediaType, err := prepareInput(&input, 18)
	if err != nil {
		t.Fatalf("prepareInput: %v", err)
	}
	if mediaType != "video" {
		t.Fatalf("mediaType = %q", mediaType)
	}
	if len(topics) != 2 || topics[0] != "话题" || topics[1] != "另一个" {
		t.Fatalf("topics = %#v", topics)
	}
}

func TestVisibilityAndScheduleValidation(t *testing.T) {
	now := time.Date(2026, 12, 31, 18, 0, 0, 0, chinaLocation)
	for _, value := range []string{"", "public", "private", "mutual", "公开可见", "仅自己可见", "仅互关好友可见"} {
		if _, err := normalizeVisibility(value); err != nil {
			t.Fatalf("normalizeVisibility(%q): %v", value, err)
		}
	}
	if _, err := normalizeVisibility("只给谁看"); err == nil {
		t.Fatal("normalizeVisibility accepted unsupported scope")
	}
	if got, err := normalizeScheduledAt("2026-12-31 20:00", now); err != nil || got != "2026-12-31 20:00" {
		t.Fatalf("normalizeScheduledAt = %q, %v", got, err)
	}
	if got, err := normalizeScheduledAt("2027-01-01T03:30:00Z", now); err != nil || got != "2027-01-01 11:30" {
		t.Fatalf("RFC3339 schedule = %q, %v", got, err)
	}
	for _, value := range []string{"2026-12-31 18:30", "2027-01-15 00:00", "not-a-date"} {
		if _, err := normalizeScheduledAt(value, now); err == nil {
			t.Fatalf("normalizeScheduledAt(%q) succeeded", value)
		}
	}
}

func TestPublishAcceptsImages(t *testing.T) {
	dir := t.TempDir()
	image := filepath.Join(dir, "image.jpg")
	if err := os.WriteFile(image, []byte("image"), 0o600); err != nil {
		t.Fatal(err)
	}
	input := Input{AccountID: "a", Images: []string{image}, Title: "图文标题"}
	topics, mediaType, err := prepareInput(&input, 18)
	if err != nil {
		t.Fatalf("prepareInput: %v", err)
	}
	if mediaType != "image" || len(topics) != 0 || input.Images[0] != image {
		t.Fatalf("mediaType=%q topics=%#v images=%#v", mediaType, topics, input.Images)
	}
}

func TestPublishAcceptsVideoCover(t *testing.T) {
	dir := t.TempDir()
	video := filepath.Join(dir, "video.mp4")
	cover := filepath.Join(dir, "cover.jpg")
	if err := os.WriteFile(video, []byte("video"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cover, []byte("cover"), 0o600); err != nil {
		t.Fatal(err)
	}
	input := Input{AccountID: "a", Video: video, Cover: cover, Title: "视频标题"}
	if _, mediaType, err := prepareInput(&input, 18); err != nil {
		t.Fatalf("prepareInput: %v", err)
	} else if mediaType != "video" || input.Cover != cover {
		t.Fatalf("mediaType=%q cover=%q", mediaType, input.Cover)
	}
}
