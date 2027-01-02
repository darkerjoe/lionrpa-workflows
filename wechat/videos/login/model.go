// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/videos/login/model
// +----------------------------------------------------------------------
package login

import (
	"encoding/json"
	"time"
)

// Input is the JSON input accepted by the 视频号 login-check workflow.
type Input struct {
	AccountID        string `json:"account_id"`
	VideoAccountName string `json:"video_account_name,omitempty"`
}

// Output is the login-check result. It does not modify platform content.
type Output struct {
	AccountID string    `json:"account_id"`
	LoggedIn  bool      `json:"logged_in"`
	FinalURL  string    `json:"final_url"`
	CheckedAt time.Time `json:"checked_at"`
}

var inputSchema = json.RawMessage(`{
  "type": "object",
  "additionalProperties": false,
  "required": ["account_id"],
  "properties": {
    "account_id": {"type": "string", "minLength": 1, "description": "Execution account ID from RPA account registry"},
    "video_account_name": {"type": "string", "description": "Optional target video account display name when the login page shows an account chooser"}
  }
}`)
