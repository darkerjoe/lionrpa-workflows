// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: xiaohongshu/notes/publish/model
// +----------------------------------------------------------------------
package publish

import "encoding/json"

// Input is the JSON input for Xiaohongshu video-note publishing.
type Input struct {
	AccountID   string   `json:"account_id"`
	Video       string   `json:"video"`
	Title       string   `json:"title"`
	Description string   `json:"description,omitempty"`
	Topics      []string `json:"topics,omitempty"`
	DryRun      bool     `json:"dry_run,omitempty"`
}

// Output describes one publish attempt.
type Output struct {
	Published         bool     `json:"published"`
	DryRun            bool     `json:"dry_run"`
	FinalURL          string   `json:"final_url"`
	Title             string   `json:"title"`
	Topics            []string `json:"topics,omitempty"`
	PlatformNoteID    string   `json:"platform_note_id,omitempty"`
	NoteURL           string   `json:"note_url,omitempty"`
	BackfillConfirmed bool     `json:"backfill_confirmed"`
}

var inputSchema = json.RawMessage(`{
  "type": "object",
  "additionalProperties": false,
  "required": ["account_id", "video", "title"],
  "properties": {
    "account_id": {"type": "string", "minLength": 1},
    "video": {"type": "string", "minLength": 1},
    "title": {"type": "string", "minLength": 1, "maxLength": 20},
    "description": {"type": "string"},
    "topics": {"type": "array", "items": {"type": "string"}},
    "dry_run": {"type": "boolean"}
  }
}`)
