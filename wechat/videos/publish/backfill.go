// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/videos/publish/backfill
// +----------------------------------------------------------------------
package publish

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/darkerjoe/lionrpa-workflows/wechat/internal/platform"
)

type publishPostListResponse struct {
	ErrCode int    `json:"errCode"`
	ErrMsg  string `json:"errMsg"`
	Data    struct {
		List []struct {
			ObjectID   string `json:"objectId"`
			CreateTime int64  `json:"createTime"`
			Status     int    `json:"status"`
			Desc       struct {
				Description string `json:"description"`
				ShortTitle  []struct {
					ShortTitle string `json:"shortTitle"`
				} `json:"shortTitle"`
			} `json:"desc"`
		} `json:"list"`
		TotalCount int `json:"totalCount"`
	} `json:"data"`
}

func (w *PublishWorkflow) findPublishedViaAPI(
	ctx context.Context,
	page *platform.Page,
	title string,
	sinceUnix int64,
) (platform.Video, bool, error) {
	script := fmt.Sprintf(`(async () => {
		const store = window._store || {};
		let aid = '';
		try {
			aid = JSON.parse(localStorage.getItem('__ml::aid') || '""') || '';
		} catch (e) {
			aid = '';
		}
		const device = localStorage.getItem('_finger_print_device_id') || '';
		const path = %q;
		const url = path + '?_aid=' + encodeURIComponent(aid) + '&_rid=' + Date.now().toString(36) + '-' + Math.random().toString(36).slice(2) + '&_pageUrl=' + encodeURIComponent(location.href);
		const response = await fetch(url, {
			method: 'POST',
			credentials: 'include',
			headers: {
				'X-WECHAT-UIN': (store.userStore && store.userStore.fakeUin) || '0000000000',
				'finger-print-device-id': device,
				'Content-Type': 'application/json'
			},
			body: JSON.stringify({
				pageSize: %d,
				currentPage: 1,
				userpageType: 11,
				stickyOrder: true,
				timestamp: String(Date.now()),
				_log_finder_uin: '',
				_log_finder_id: (store.userStore && store.userStore.finder && store.userStore.finder.finderUsername) || '',
				rawKeyBuff: '',
				pluginSessionId: null,
				scene: 7,
				reqScene: 7
			})
		});
		const text = await response.text();
		let data;
		try {
			data = JSON.parse(text);
		} catch (e) {
			data = {errCode: -1, errMsg: 'invalid json response', data: {}};
		}
		if (!response.ok && data.errCode === 0) {
			data.errCode = response.status;
			data.errMsg = 'HTTP ' + response.status;
		}
		return data;
	})()`, w.contentListPath, w.backfillPageSize)
	raw, err := page.Eval(ctx, script)
	if err != nil {
		return platform.Video{}, false, err
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return platform.Video{}, false, err
	}
	var response publishPostListResponse
	if err := json.Unmarshal(encoded, &response); err != nil {
		return platform.Video{}, false, err
	}
	if response.ErrCode != 0 {
		return platform.Video{}, false, fmt.Errorf("video content API: errCode=%d errMsg=%s", response.ErrCode, response.ErrMsg)
	}
	target := strings.TrimSpace(title)
	for _, item := range response.Data.List {
		if item.Status != 1 || item.CreateTime < sinceUnix {
			continue
		}
		shortTitle := ""
		if len(item.Desc.ShortTitle) > 0 {
			shortTitle = strings.TrimSpace(item.Desc.ShortTitle[0].ShortTitle)
		}
		if shortTitle == target || strings.TrimSpace(item.Desc.Description) == target {
			return platform.Video{PlatformID: item.ObjectID, Title: shortTitle}, true, nil
		}
	}
	return platform.Video{}, false, nil
}

func (w *PublishWorkflow) fetchShortLink(
	ctx context.Context,
	page *platform.Page,
	exportID string,
) (string, error) {
	script := fmt.Sprintf(`(async () => {
		const store = window._store || {};
		let aid = '';
		try {
			aid = JSON.parse(localStorage.getItem('__ml::aid') || '""') || '';
		} catch (e) {
			aid = '';
		}
		const device = localStorage.getItem('_finger_print_device_id') || '';
		const path = %q;
		const url = path + '?_aid=' + encodeURIComponent(aid) + '&_rid=' + Date.now().toString(36) + '-' + Math.random().toString(36).slice(2) + '&_pageUrl=' + encodeURIComponent(location.href);
		const response = await fetch(url, {
			method: 'POST',
			credentials: 'include',
			headers: {
				'X-WECHAT-UIN': (store.userStore && store.userStore.fakeUin) || '0000000000',
				'finger-print-device-id': device,
				'Content-Type': 'application/json'
			},
			body: JSON.stringify({exportId: %q})
		});
		const text = await response.text();
		let data;
		try {
			data = JSON.parse(text);
		} catch (e) {
			data = {errCode: -1, errMsg: 'invalid json response', data: {}};
		}
		return data;
	})()`, w.shortLinkPath, exportID)
	raw, err := page.Eval(ctx, script)
	if err != nil {
		return "", err
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return "", err
	}
	var response struct {
		ErrCode int    `json:"errCode"`
		ErrMsg  string `json:"errMsg"`
		Data    struct {
			ShortURL string `json:"shortUrl"`
		} `json:"data"`
	}
	if err := json.Unmarshal(encoded, &response); err != nil {
		return "", err
	}
	if response.ErrCode != 0 {
		return "", fmt.Errorf("video short link API: errCode=%d errMsg=%s", response.ErrCode, response.ErrMsg)
	}
	return response.Data.ShortURL, nil
}
