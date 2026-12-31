// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: xiaohongshu/notes/search/model
// +----------------------------------------------------------------------
package search

import (
	"encoding/json"
	"time"
)

// Input is the JSON input for public Xiaohongshu note search.
type Input struct {
	AccountID string `json:"account_id"`
	Keyword   string `json:"keyword"`
	MaxItems  int    `json:"max_items,omitempty"`
}

// Item is one note card from the public search result page.
type Item struct {
	PlatformID      string `json:"platform_id"`
	Title           string `json:"title"`
	Author          string `json:"author"`
	AuthorID        string `json:"author_id,omitempty"`
	AuthorURL       string `json:"author_url,omitempty"`
	PublishedAtText string `json:"published_at_text,omitempty"`
	Likes           string `json:"likes,omitempty"`
	MediaType       string `json:"media_type,omitempty"`
	CoverURL        string `json:"cover_url,omitempty"`
	URL             string `json:"url"`
	AccessURL       string `json:"access_url,omitempty"`
	XSecToken       string `json:"xsec_token,omitempty"`
}

// Output is the public search result.
type Output struct {
	Keyword      string    `json:"keyword"`
	SourceURL    string    `json:"source_url"`
	CapturedAt   time.Time `json:"captured_at"`
	VisibleCount int       `json:"visible_count"`
	Truncated    bool      `json:"truncated"`
	Items        []Item    `json:"items"`
}

var inputSchema = json.RawMessage(`{
  "type": "object",
  "additionalProperties": false,
  "required": ["account_id", "keyword"],
  "properties": {
    "account_id": {"type": "string", "minLength": 1},
    "keyword": {"type": "string", "minLength": 1},
    "max_items": {"type": "integer", "minimum": 1, "maximum": 100}
  }
}`)
