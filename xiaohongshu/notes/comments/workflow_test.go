// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: xiaohongshu/notes/comments/workflow_test
// +----------------------------------------------------------------------
package comments

import (
	"encoding/json"
	"testing"
)

func TestCommentsMetadata(t *testing.T) {
	wf := New()
	if wf.Name() != "xiaohongshu.notes.comments" {
		t.Fatalf("Name = %q", wf.Name())
	}
	if wf.Version() != "0.2.0" {
		t.Fatalf("Version = %q", wf.Version())
	}
	if !json.Valid(wf.InputSchema()) {
		t.Fatal("input schema is invalid")
	}
}

func TestCommentsInputValidation(t *testing.T) {
	wf := New()
	for _, input := range []Input{
		{URL: "https://www.xiaohongshu.com/explore/abc"},
		{AccountID: "a"},
		{AccountID: "a", URL: "https://example.com/explore/abc"},
		{AccountID: "a", URL: "https://www.xiaohongshu.com/explore/abc", MaxComments: 501},
	} {
		got := input
		if err := wf.prepareInput(&got); err == nil {
			t.Fatalf("prepareInput(%+v) succeeded", input)
		}
	}
	input := Input{AccountID: "a", URL: "https://www.xiaohongshu.com/explore/abc?xsec_token=token"}
	if err := wf.prepareInput(&input); err != nil {
		t.Fatalf("prepareInput: %v", err)
	}
	if input.MaxComments != wf.opts.DefaultMaxComments {
		t.Fatalf("MaxComments = %d", input.MaxComments)
	}
}

func TestCommentsTrimAndCount(t *testing.T) {
	comments := []Comment{
		{CommentID: "1", Replies: []Comment{{CommentID: "2"}, {CommentID: "3"}}},
		{CommentID: "4", Replies: []Comment{{CommentID: "5"}}},
	}
	if got := countComments(comments); got != 5 {
		t.Fatalf("countComments = %d", got)
	}
	trimmed := trimComments(comments, 3)
	if got := countComments(trimmed); got != 3 {
		t.Fatalf("trimmed count = %d", got)
	}
	if len(trimmed[0].Replies) != 2 {
		t.Fatalf("first replies = %#v", trimmed[0].Replies)
	}
}

func TestNoteIDExtraction(t *testing.T) {
	if got := noteID("https://www.xiaohongshu.com/explore/6b2b98fb0000000026011cc2?xsec_token=x"); got != "6b2b98fb0000000026011cc2" {
		t.Fatalf("noteID = %q", got)
	}
	if got := noteID("https://www.xiaohongshu.com/search_result/abc"); got != "" {
		t.Fatalf("search noteID = %q", got)
	}
}
