// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/videos/publish/model
// +----------------------------------------------------------------------
package publish

import "encoding/json"

// Input is the JSON input accepted by the 视频号 publish workflow.
type Input struct {
	AccountID   string   `json:"account_id"`
	Video       string   `json:"video"`
	Cover       string   `json:"cover,omitempty"`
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
	PlatformVideoID   string   `json:"platform_video_id,omitempty"`
	VideoURL          string   `json:"video_url,omitempty"`
	BackfillConfirmed bool     `json:"backfill_confirmed"`
}

var inputSchema = json.RawMessage(`{
  "type": "object",
  "additionalProperties": false,
  "required": ["account_id", "video", "title"],
  "properties": {
    "account_id": {"type": "string", "minLength": 1, "description": "Execution account ID from RPA account registry"},
    "video": {"type": "string", "minLength": 1, "description": "Local video file path"},
    "cover": {"type": "string", "description": "Optional local cover image path"},
    "title": {"type": "string", "minLength": 1, "description": "Short title"},
    "description": {"type": "string", "description": "Optional video description; defaults to title"},
    "topics": {
      "type": "array",
      "items": {"type": "string", "minLength": 1},
      "description": "Hashtags appended to the description"
    },
    "dry_run": {"type": "boolean", "description": "Fill the form without publishing"}
  }
}`)
