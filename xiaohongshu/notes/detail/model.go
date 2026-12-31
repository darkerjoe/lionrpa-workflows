// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: xiaohongshu/notes/detail/model
// +----------------------------------------------------------------------
package detail

import (
	"encoding/json"
	"time"
)

// Input is the JSON input for one public Xiaohongshu note detail.
type Input struct {
	AccountID string `json:"account_id"`
	URL       string `json:"url"`
}

// Author is the note author.
type Author struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url,omitempty"`
}

// Metrics are the note interaction fields as displayed by XHS.
type Metrics struct {
	Likes     string `json:"likes,omitempty"`
	Comments  string `json:"comments,omitempty"`
	Favorites string `json:"favorites,omitempty"`
	Shares    string `json:"shares,omitempty"`
}

// Image is one note image or video cover.
type Image struct {
	URL    string `json:"url"`
	Width  int    `json:"width,omitempty"`
	Height int    `json:"height,omitempty"`
}

// Video is the selected video stream for a video note.
type Video struct {
	URL        string   `json:"url"`
	BackupURLs []string `json:"backup_urls,omitempty"`
	Width      int      `json:"width,omitempty"`
	Height     int      `json:"height,omitempty"`
	DurationMS int64    `json:"duration_ms,omitempty"`
	Codec      string   `json:"codec,omitempty"`
	Format     string   `json:"format,omitempty"`
	Bitrate    int64    `json:"bitrate,omitempty"`
	Default    bool     `json:"default,omitempty"`
}

// Output is one public note detail.
type Output struct {
	NoteID         string    `json:"note_id"`
	SourceURL      string    `json:"source_url"`
	AccessURL      string    `json:"access_url"`
	XSecToken      string    `json:"xsec_token,omitempty"`
	Type           string    `json:"type,omitempty"`
	MediaType      string    `json:"media_type"`
	Title          string    `json:"title"`
	Description    string    `json:"description,omitempty"`
	DescriptionRaw string    `json:"description_raw,omitempty"`
	Tags           []string  `json:"tags,omitempty"`
	PublishedAt    string    `json:"published_at,omitempty"`
	IPLocation     string    `json:"ip_location,omitempty"`
	Author         Author    `json:"author"`
	Metrics        Metrics   `json:"metrics"`
	Images         []Image   `json:"images,omitempty"`
	CoverURL       string    `json:"cover_url,omitempty"`
	Video          *Video    `json:"video,omitempty"`
	CapturedAt     time.Time `json:"captured_at"`
}

var inputSchema = json.RawMessage(`{
  "type": "object",
  "additionalProperties": false,
  "required": ["account_id", "url"],
  "properties": {
    "account_id": {"type": "string", "minLength": 1},
    "url": {"type": "string", "minLength": 1}
  }
}`)
