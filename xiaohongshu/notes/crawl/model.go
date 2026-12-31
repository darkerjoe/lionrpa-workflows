// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: xiaohongshu/notes/crawl/model
// +----------------------------------------------------------------------
package crawl

import (
	"encoding/json"
	"time"
)

// Input is the JSON input for the Xiaohongshu note-list crawl.
type Input struct {
	AccountID string `json:"account_id"`
	MaxItems  int    `json:"max_items,omitempty"`
}

// Profile is the creator profile header exposed by the creator platform.
type Profile struct {
	Name              string `json:"name"`
	XHSID             string `json:"xhs_id"`
	Bio               string `json:"bio,omitempty"`
	Following         int    `json:"following"`
	Followers         int    `json:"followers"`
	LikesAndFavorites int    `json:"likes_and_favorites"`
	NoteCount         int    `json:"note_count"`
}

// Note is one published note from the creator note manager.
type Note struct {
	PlatformID  string            `json:"platform_id"`
	Title       string            `json:"title"`
	Type        string            `json:"type,omitempty"`
	PublishedAt string            `json:"published_at,omitempty"`
	URL         string            `json:"url,omitempty"`
	CoverURL    string            `json:"cover_url,omitempty"`
	Metrics     map[string]string `json:"metrics,omitempty"`
}

// Output is the read-only crawl result.
type Output struct {
	SourceURL    string    `json:"source_url"`
	CapturedAt   time.Time `json:"captured_at"`
	Profile      *Profile  `json:"profile,omitempty"`
	VisibleCount int       `json:"visible_count"`
	TotalCount   int       `json:"total_count"`
	Truncated    bool      `json:"truncated"`
	Items        []Note    `json:"items"`
}

var inputSchema = json.RawMessage(`{
  "type": "object",
  "additionalProperties": false,
  "required": ["account_id"],
  "properties": {
    "account_id": {"type": "string", "minLength": 1, "description": "Execution account ID from RPA account registry"},
    "max_items": {"type": "integer", "minimum": 1, "maximum": 100}
  }
}`)
