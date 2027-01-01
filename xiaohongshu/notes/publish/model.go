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

// Input is the JSON input for Xiaohongshu video/image note publishing.
type Input struct {
	AccountID         string   `json:"account_id"`
	Video             string   `json:"video,omitempty"`
	Images            []string `json:"images,omitempty"`
	Cover             string   `json:"cover,omitempty"`
	CoverCrop         string   `json:"cover_crop,omitempty"`
	CoverIndex        int      `json:"cover_index,omitempty"`
	ImageOrder        []int    `json:"image_order,omitempty"`
	Title             string   `json:"title"`
	Description       string   `json:"description,omitempty"`
	Topics            []string `json:"topics,omitempty"`
	Visibility        string   `json:"visibility,omitempty"`
	VisibilityUsers   []string `json:"visibility_users,omitempty"`
	VisibilityUserIDs []string `json:"visibility_user_ids,omitempty"`
	ScheduledAt       string   `json:"scheduled_at,omitempty"`
	DryRun            bool     `json:"dry_run,omitempty"`
}

// Output describes one publish attempt.
type Output struct {
	Published         bool     `json:"published"`
	DryRun            bool     `json:"dry_run"`
	FinalURL          string   `json:"final_url"`
	Title             string   `json:"title"`
	MediaType         string   `json:"media_type,omitempty"`
	Topics            []string `json:"topics,omitempty"`
	Visibility        string   `json:"visibility,omitempty"`
	VisibilityUsers   []string `json:"visibility_users,omitempty"`
	VisibilityUserIDs []string `json:"visibility_user_ids,omitempty"`
	ScheduledAt       string   `json:"scheduled_at,omitempty"`
	Scheduled         bool     `json:"scheduled"`
	PlatformNoteID    string   `json:"platform_note_id,omitempty"`
	NoteURL           string   `json:"note_url,omitempty"`
	CoverUploaded     bool     `json:"cover_uploaded"`
	CoverCrop         string   `json:"cover_crop,omitempty"`
	BackfillConfirmed bool     `json:"backfill_confirmed"`
}

var inputSchema = json.RawMessage(`{
  "type": "object",
  "additionalProperties": false,
  "required": ["account_id", "title"],
  "anyOf": [
    {"required": ["video"]},
    {"required": ["images"]}
  ],
  "properties": {
    "account_id": {"type": "string", "minLength": 1},
    "video": {"type": "string", "minLength": 1},
    "images": {"type": "array", "items": {"type": "string", "minLength": 1}, "minItems": 1},
    "cover": {"type": "string", "minLength": 1},
    "cover_crop": {"type": "string"},
    "cover_index": {"type": "integer", "minimum": 0},
    "image_order": {"type": "array", "items": {"type": "integer", "minimum": 0}},
    "title": {"type": "string", "minLength": 1, "maxLength": 20},
    "description": {"type": "string"},
    "topics": {"type": "array", "items": {"type": "string"}},
    "visibility": {"type": "string", "enum": ["public", "private", "mutual", "include", "exclude"]},
    "visibility_users": {"type": "array", "items": {"type": "string", "minLength": 1}},
    "visibility_user_ids": {"type": "array", "items": {"type": "string", "pattern": "^[0-9a-fA-F]{24}$"}},
    "scheduled_at": {"type": "string"},
    "dry_run": {"type": "boolean"}
  }
}`)
