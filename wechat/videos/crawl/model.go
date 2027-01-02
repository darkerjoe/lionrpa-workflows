// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/videos/crawl/model
// +----------------------------------------------------------------------
package crawl

import (
	"encoding/json"
	"time"
)

// Input is the JSON input accepted by the 视频号 published-video crawl workflow.
type Input struct {
	AccountID  string `json:"account_id"`
	MaxItems   int    `json:"max_items,omitempty"`
	MatchTitle string `json:"match_title,omitempty"`
}

// Video is one normalized video item from the content-management list.
type Video struct {
	PlatformID        string            `json:"platform_id,omitempty"`
	Title             string            `json:"title"`
	ShortTitle        string            `json:"short_title,omitempty"`
	Description       string            `json:"description,omitempty"`
	Status            string            `json:"status,omitempty"`
	PublishedAt       string            `json:"published_at,omitempty"`
	URL               string            `json:"url,omitempty"`
	CoverURL          string            `json:"cover_url,omitempty"`
	Metrics           map[string]string `json:"metrics,omitempty"`
	Comments          []map[string]any  `json:"comments"`
	CommentsTruncated bool              `json:"comments_truncated"`
}

// Profile is the public profile header of the logged-in 视频号.
type Profile struct {
	Name       string `json:"name"`
	FinderID   string `json:"finder_id"`
	AvatarURL  string `json:"avatar_url,omitempty"`
	VideoCount *int   `json:"video_count,omitempty"`
	Followers  *int   `json:"followers,omitempty"`
}

// Output is the read-only crawl result with source and capture metadata.
type Output struct {
	SourceURL    string    `json:"source_url"`
	CapturedAt   time.Time `json:"captured_at"`
	Profile      *Profile  `json:"profile,omitempty"`
	VisibleCount int       `json:"visible_count"`
	TotalCount   int       `json:"total_count"`
	Truncated    bool      `json:"truncated"`
	MatchTitle   string    `json:"match_title,omitempty"`
	Matched      []Video   `json:"matched,omitempty"`
	Items        []Video   `json:"items"`
}

var inputSchema = json.RawMessage(`{
  "type": "object",
  "additionalProperties": false,
  "required": ["account_id"],
  "properties": {
    "account_id": {"type": "string", "minLength": 1, "description": "Execution account ID from RPA account registry"},
    "max_items": {
      "type": "integer",
      "minimum": 1,
      "maximum": 100,
      "description": "Maximum items to return; defaults to 20"
    },
    "match_title": {"type": "string", "description": "Optional exact title match for publish backfill"}
  }
}`)
