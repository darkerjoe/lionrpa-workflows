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
	"strings"
	"testing"
	"time"
)

func TestPublishMetadata(t *testing.T) {
	wf := New()
	if wf.Name() != "xiaohongshu.notes.publish" {
		t.Fatalf("Name = %q", wf.Name())
	}
	if wf.Version() != "0.5.0" {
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
		{AccountID: "a", Video: video, Title: "标题", Visibility: "include"},
		{AccountID: "a", Video: video, Title: "标题", Visibility: "public", VisibilityUsers: []string{"用户"}},
		{AccountID: "a", Video: video, Title: "标题", Visibility: "exclude", VisibilityUsers: []string{"用户"}, ScheduledAt: "not-a-time"},
		{AccountID: "a", Video: video, Title: "标题", CoverCrop: "3:4"},
		{AccountID: "a", Video: video, Title: "标题", Cover: image, CoverCrop: "9:16"},
		{AccountID: "a", Images: []string{image}, Title: "标题", CoverIndex: 2},
		{AccountID: "a", Images: []string{image, image}, Title: "标题", ImageOrder: []int{0}},
		{AccountID: "a", Images: []string{image}, Title: "标题", ImageOrder: []int{0, 0}},
		{AccountID: "a", Images: []string{image}, Title: "标题", ImageOrder: []int{0}, CoverIndex: 1},
		{AccountID: "a", Images: []string{image}, Title: "标题", CoverCrop: "2:1"},
		{AccountID: "a", Video: video, Title: "标题", CoverAI: true},
		{AccountID: "a", Video: video, Title: "标题", CoverAI: true, AcceptAICoverTerms: true, CoverTemplate: "美食"},
		{AccountID: "a", Video: video, Title: "标题", Cover: image, CoverAI: true, AcceptAICoverTerms: true},
		{AccountID: "a", Images: []string{image}, Title: "标题", CoverCrop: "1:1", CoverTemplate: "美食"},
		{AccountID: "a", Images: []string{image}, Title: "标题", CoverAIIndex: -1, AcceptAICoverTerms: true, CoverAI: true},
	}
	for _, input := range cases {
		if _, _, err := prepareInput(&input, 1); err == nil {
			t.Fatalf("prepareInput(%+v) succeeded, want error", input)
		}
	}
}

func TestPublishCoverModes(t *testing.T) {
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
		{AccountID: "a", Video: video, Title: "标题", CoverAI: true, AcceptAICoverTerms: true},
		{AccountID: "a", Video: video, Title: "标题", CoverTemplate: " 美食 ", CoverTemplateIndex: 1},
		{AccountID: "a", Images: []string{image}, Title: "标题", CoverAI: true, AcceptAICoverTerms: true},
		{AccountID: "a", Images: []string{image}, Title: "标题", CoverTemplate: "无模板"},
	}
	for _, input := range cases {
		got := input
		if _, _, err := prepareInput(&got, 1); err != nil {
			t.Fatalf("prepareInput(%+v): %v", input, err)
		}
		if got.CoverTemplate != strings.TrimSpace(got.CoverTemplate) {
			t.Fatalf("cover template not trimmed: %q", got.CoverTemplate)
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
	if got, err := normalizeVisibility("只给谁看"); err != nil || got != "include" {
		t.Fatalf("normalizeVisibility(只给谁看) = %q, %v", got, err)
	}
	if _, err := normalizeVisibility("只给谁看X"); err == nil {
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

func TestPublishImageOrderAndCoverCrop(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "one.jpg")
	second := filepath.Join(dir, "two.jpg")
	if err := os.WriteFile(first, []byte("one"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(second, []byte("two"), 0o600); err != nil {
		t.Fatal(err)
	}
	orderInput := Input{
		AccountID:  "a",
		Images:     []string{first, second},
		Title:      "标题",
		ImageOrder: []int{1, 0},
		CoverCrop:  "3:4",
	}
	if _, mediaType, err := prepareInput(&orderInput, 18); err != nil {
		t.Fatalf("prepareInput order: %v", err)
	} else if mediaType != "image" || orderInput.Images[0] != second || orderInput.Images[1] != first {
		t.Fatalf("order = %#v, %q", orderInput.Images, mediaType)
	}
	coverInput := Input{AccountID: "a", Images: []string{first, second}, Title: "标题", CoverIndex: 1}
	if _, _, err := prepareInput(&coverInput, 18); err != nil {
		t.Fatalf("prepareInput cover: %v", err)
	}
	if coverInput.Images[0] != second {
		t.Fatalf("cover images = %#v", coverInput.Images)
	}
}

func TestPublishCustomVisibilityUserIDs(t *testing.T) {
	dir := t.TempDir()
	video := filepath.Join(dir, "video.mp4")
	if err := os.WriteFile(video, []byte("video"), 0o600); err != nil {
		t.Fatal(err)
	}
	input := Input{
		AccountID:         "a",
		Video:             video,
		Title:             "标题",
		Visibility:        "include",
		VisibilityUserIDs: []string{" 63A8E0D40000000026007974 ", "63a8e0d40000000026007974", "63a8e0d40000000026007975"},
	}
	if _, _, err := prepareInput(&input, 18); err != nil {
		t.Fatalf("prepareInput: %v", err)
	}
	if len(input.VisibilityUserIDs) != 2 || input.VisibilityUserIDs[0] != "63a8e0d40000000026007974" ||
		input.VisibilityUserIDs[1] != "63a8e0d40000000026007975" {
		t.Fatalf("VisibilityUserIDs = %#v", input.VisibilityUserIDs)
	}
	invalid := input
	invalid.VisibilityUserIDs = []string{"user-1"}
	if _, _, err := prepareInput(&invalid, 18); err == nil {
		t.Fatal("invalid visibility_user_ids accepted")
	}
	invalid = input
	invalid.Visibility = "public"
	if _, _, err := prepareInput(&invalid, 18); err == nil {
		t.Fatal("visibility_user_ids accepted for public visibility")
	}
}

func TestFindVisibilityUserByID(t *testing.T) {
	body := `{"success":true,"code":0,"data":{"user_list":[
		{"user_id":"63a8e0d40000000026007975","nick_name":"其他用户"},
		{"user_id":"63a8e0d40000000026007974","nick_name":"静止说流量"}
	]}}`
	index, nickname, err := findVisibilityUser(body, "63a8e0d40000000026007974")
	if err != nil {
		t.Fatal(err)
	}
	if index != 1 || nickname != "静止说流量" {
		t.Fatalf("index/nickname = %d/%q", index, nickname)
	}
	if _, _, err := findVisibilityUser(body, "000000000000000000000000"); err == nil {
		t.Fatal("missing user ID did not fail")
	}
}

func TestPublishCustomVisibility(t *testing.T) {
	dir := t.TempDir()
	video := filepath.Join(dir, "video.mp4")
	if err := os.WriteFile(video, []byte("video"), 0o600); err != nil {
		t.Fatal(err)
	}
	input := Input{
		AccountID:       "a",
		Video:           video,
		Title:           "标题",
		Visibility:      "只给谁看",
		VisibilityUsers: []string{" 用户A ", "用户A", "用户B"},
	}
	if _, _, err := prepareInput(&input, 18); err != nil {
		t.Fatalf("prepareInput: %v", err)
	}
	if input.Visibility != "include" {
		t.Fatalf("Visibility = %q", input.Visibility)
	}
	if len(input.VisibilityUsers) != 2 || input.VisibilityUsers[0] != "用户A" || input.VisibilityUsers[1] != "用户B" {
		t.Fatalf("VisibilityUsers = %#v", input.VisibilityUsers)
	}
}
