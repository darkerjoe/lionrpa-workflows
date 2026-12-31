// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: xiaohongshu/notes/comments/model
// +----------------------------------------------------------------------
package comments

import (
	"encoding/json"
	"time"
)

// Input is the JSON input for Xiaohongshu note comment collection.
type Input struct {
	AccountID   string `json:"account_id"`
	URL         string `json:"url"`
	MaxComments int    `json:"max_comments,omitempty"`
}

// Comment is one public comment or reply.
type Comment struct {
	CommentID string    `json:"comment_id"`
	Author    string    `json:"author"`
	AuthorID  string    `json:"author_id,omitempty"`
	Content   string    `json:"content"`
	Likes     string    `json:"likes,omitempty"`
	DateText  string    `json:"date_text,omitempty"`
	Location  string    `json:"location,omitempty"`
	IsAuthor  bool      `json:"is_author"`
	Replies   []Comment `json:"replies,omitempty"`
}

// Output is one note detail with comments.
type Output struct {
	NoteID        string    `json:"note_id"`
	SourceURL     string    `json:"source_url"`
	Title         string    `json:"title,omitempty"`
	Description   string    `json:"description,omitempty"`
	CommentCount  *int      `json:"comment_count,omitempty"`
	CapturedCount int       `json:"captured_count"`
	Truncated     bool      `json:"truncated"`
	CapturedAt    time.Time `json:"captured_at"`
	Comments      []Comment `json:"comments"`
}

var inputSchema = json.RawMessage(`{
  "type": "object",
  "additionalProperties": false,
  "required": ["account_id", "url"],
  "properties": {
    "account_id": {"type": "string", "minLength": 1},
    "url": {"type": "string", "minLength": 1},
    "max_comments": {"type": "integer", "minimum": 1, "maximum": 500}
  }
}`)
