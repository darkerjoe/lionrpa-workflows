// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/internal/platform/account
// +----------------------------------------------------------------------
package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// VideoAccountSelection describes whether the login page presented a video
// account chooser and whether the requested account was selected.
type VideoAccountSelection struct {
	Chooser  bool `json:"chooser"`
	Selected bool `json:"selected"`
}

// SelectVideoAccount selects a video account by its display name on a
// video-account chooser page. It returns without selecting when the current
// page is not an account chooser.
func SelectVideoAccount(
	ctx context.Context,
	page *Page,
	name string,
	timeout time.Duration,
	pollInterval time.Duration,
) (VideoAccountSelection, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return VideoAccountSelection{}, nil
	}
	if pollInterval <= 0 {
		pollInterval = 500 * time.Millisecond
	}
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	quotedName, err := json.Marshal(name)
	if err != nil {
		return VideoAccountSelection{}, err
	}
	script := fmt.Sprintf(`(() => {
		const target = %s;
		const body = document.body ? (document.body.innerText || '') : '';
		const chooser = body.includes('选择视频号登录');
		if (!chooser) return {chooser: false, selected: false};
		const nodes = [...document.querySelectorAll('*')].filter(
			(el) => el.children.length === 0 && (el.textContent || '').trim() === target
		);
		if (nodes.length === 0) return {chooser: true, selected: false};
		nodes[0].click();
		return {chooser: true, selected: true};
	})()`, string(quotedName))
	deadline := time.Now().Add(timeout)
	var last VideoAccountSelection
	for {
		raw, err := page.Eval(ctx, script)
		if err == nil && raw != nil {
			encoded, encodeErr := json.Marshal(raw)
			if encodeErr != nil {
				return last, encodeErr
			}
			if decodeErr := json.Unmarshal(encoded, &last); decodeErr != nil {
				return last, decodeErr
			}
			if last.Selected {
				return last, nil
			}
		}
		if err != nil && ctx.Err() != nil {
			return last, ctx.Err()
		}
		if time.Now().After(deadline) {
			return last, nil
		}
		select {
		case <-ctx.Done():
			return last, ctx.Err()
		case <-time.After(pollInterval):
		}
	}
}
