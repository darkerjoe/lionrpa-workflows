// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/videos/crawl/postlist
// +----------------------------------------------------------------------
package crawl

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/darkerjoe/lionrpa-workflows/wechat/internal/platform"
)

type postListResponse struct {
	ErrCode int          `json:"errCode"`
	ErrMsg  string       `json:"errMsg"`
	Data    postListData `json:"data"`
}

type postListData struct {
	List         []postListItem `json:"list"`
	TotalCount   int            `json:"totalCount"`
	ContinueFlag bool           `json:"continueFlag"`
	LastBuff     string         `json:"lastBuff"`
}

type postListItem struct {
	ObjectID     string          `json:"objectId"`
	CreateTime   int64           `json:"createTime"`
	LikeCount    int             `json:"likeCount"`
	CommentCount int             `json:"commentCount"`
	ReadCount    int             `json:"readCount"`
	ForwardCount int             `json:"forwardCount"`
	FavCount     int             `json:"favCount"`
	Status       int             `json:"status"`
	CommentList  json.RawMessage `json:"commentList"`
	Desc         postDescription `json:"desc"`
}

type postDescription struct {
	Description string           `json:"description"`
	ShortTitle  []postShortTitle `json:"shortTitle"`
	Media       []postMedia      `json:"media"`
}

type postShortTitle struct {
	ShortTitle string `json:"shortTitle"`
}

type postMedia struct {
	CoverURL string `json:"coverUrl"`
	ThumbURL string `json:"thumbUrl"`
}

type commentListResponse struct {
	ErrCode int             `json:"errCode"`
	ErrMsg  string          `json:"errMsg"`
	Data    commentListData `json:"data"`
}

type commentListData struct {
	Comments         []map[string]any `json:"comment"`
	LastBuff         string           `json:"lastBuff"`
	CommentCount     int              `json:"commentCount"`
	DownContinueFlag int              `json:"downContinueFlag"`
}

func (w *CrawlWorkflow) listPublished(
	ctx context.Context,
	page *platform.Page,
	maxItems int,
) ([]Video, int, int, error) {
	if err := w.waitForPostStore(ctx, page); err != nil {
		return nil, 0, 0, err
	}
	all := make([]postListItem, 0, maxItems)
	totalCount := 0
	currentPage := 1
	lastBuff := ""
	for currentPage <= w.maxPages {
		resp, err := w.fetchPostPage(ctx, page, currentPage, lastBuff)
		if err != nil {
			return nil, 0, 0, err
		}
		if resp.ErrCode != 0 {
			return nil, 0, 0, fmt.Errorf("video content API: errCode=%d errMsg=%s", resp.ErrCode, resp.ErrMsg)
		}
		if currentPage == 1 {
			totalCount = resp.Data.TotalCount
		}
		if len(resp.Data.List) == 0 {
			break
		}
		all = append(all, resp.Data.List...)
		if len(all) >= maxItems || !resp.Data.ContinueFlag || len(all) >= totalCount {
			break
		}
		lastBuff = resp.Data.LastBuff
		currentPage++
	}
	selected := all
	if len(selected) > maxItems {
		selected = selected[:maxItems]
	}
	videos := make([]Video, 0, len(selected))
	for _, item := range selected {
		video := videoFromPost(item)
		if item.CommentCount > 0 {
			comments, truncated, err := w.fetchComments(ctx, page, item.ObjectID)
			if err != nil {
				return nil, 0, 0, err
			}
			video.Comments = comments
			video.CommentsTruncated = truncated
		}
		if shortURL, err := w.fetchShortLink(ctx, page, item.ObjectID); err == nil {
			video.URL = shortURL
		}
		videos = append(videos, video)
	}
	return videos, len(all), totalCount, nil
}

func (w *CrawlWorkflow) waitForPostStore(ctx context.Context, page *platform.Page) error {
	deadline := time.Now().Add(w.uiTimeout)
	for {
		raw, err := page.Eval(ctx, `(() => {
			const store = window._store;
			const user = store && store.userStore;
			const finder = user && user.finder;
			return !!(user && user.fakeUin && finder && finder.finderUsername);
		})()`)
		if err == nil {
			if ready, ok := raw.(bool); ok && ready {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("video page state was not ready")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.pollInterval):
		}
	}
}

func (w *CrawlWorkflow) fetchPostPage(
	ctx context.Context,
	page *platform.Page,
	currentPage int,
	lastBuff string,
) (postListResponse, error) {
	script := fmt.Sprintf(`(async () => {
		const store = window._store || {};
		const finder = store.userStore && store.userStore.finder ? store.userStore.finder : {};
		let aid = '';
		try {
			aid = JSON.parse(localStorage.getItem('__ml::aid') || '""') || '';
		} catch (e) {
			aid = '';
		}
		const device = localStorage.getItem('_finger_print_device_id') || '';
		const path = %q;
		const url = path + '?_aid=' + encodeURIComponent(aid) + '&_rid=' + Date.now().toString(36) + '-' + Math.random().toString(36).slice(2) + '&_pageUrl=' + encodeURIComponent(location.href);
		const body = {
			pageSize: %d,
			currentPage: %d,
			userpageType: 11,
			stickyOrder: true,
			timestamp: String(Date.now()),
			_log_finder_uin: '',
			_log_finder_id: finder.finderUsername || '',
			rawKeyBuff: %q,
			pluginSessionId: null,
			scene: 7,
			reqScene: 7
		};
		const response = await fetch(url, {
			method: 'POST',
			credentials: 'include',
			headers: {
				'X-WECHAT-UIN': (store.userStore && store.userStore.fakeUin) || '0000000000',
				'finger-print-device-id': device,
				'Content-Type': 'application/json'
			},
			body: JSON.stringify(body)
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
	})()`, w.contentListPath, w.postPageSize, currentPage, lastBuff)
	raw, err := page.Eval(ctx, script)
	if err != nil {
		return postListResponse{}, fmt.Errorf("call video content API: %w", err)
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return postListResponse{}, fmt.Errorf("encode video content API result: %w", err)
	}
	var resp postListResponse
	if err := json.Unmarshal(encoded, &resp); err != nil {
		return postListResponse{}, fmt.Errorf("decode video content API result: %w", err)
	}
	return resp, nil
}

func (w *CrawlWorkflow) fetchShortLink(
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
		return "", fmt.Errorf("call video short link API: %w", err)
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

func (w *CrawlWorkflow) fetchComments(
	ctx context.Context,
	page *platform.Page,
	exportID string,
) ([]map[string]any, bool, error) {
	return fetchCommentPages(w.maxPages, func(lastBuff string) (commentListResponse, error) {
		return w.fetchCommentPage(ctx, page, exportID, lastBuff)
	})
}

func fetchCommentPages(maxPages int, fetch func(lastBuff string) (commentListResponse, error)) ([]map[string]any, bool, error) {
	all := make([]map[string]any, 0)
	lastBuff := ""
	for pageNumber := 0; pageNumber < maxPages; pageNumber++ {
		resp, err := fetch(lastBuff)
		if err != nil {
			return nil, false, err
		}
		if resp.ErrCode != 0 {
			return nil, false, fmt.Errorf("video comment API: errCode=%d errMsg=%s", resp.ErrCode, resp.ErrMsg)
		}
		all = append(all, resp.Data.Comments...)
		if resp.Data.DownContinueFlag == 0 || resp.Data.LastBuff == "" {
			return all, false, nil
		}
		lastBuff = resp.Data.LastBuff
	}
	return all, true, nil
}

func (w *CrawlWorkflow) fetchCommentPage(
	ctx context.Context,
	page *platform.Page,
	exportID string,
	lastBuff string,
) (commentListResponse, error) {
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
				lastBuff: %q,
				exportId: %q,
				commentSelection: false,
				forMcn: false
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
	})()`, w.commentListPath, lastBuff, exportID)
	raw, err := page.Eval(ctx, script)
	if err != nil {
		return commentListResponse{}, fmt.Errorf("call video comment API: %w", err)
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return commentListResponse{}, fmt.Errorf("encode video comment API result: %w", err)
	}
	var resp commentListResponse
	if err := json.Unmarshal(encoded, &resp); err != nil {
		return commentListResponse{}, fmt.Errorf("decode video comment API result: %w", err)
	}
	return resp, nil
}

func videoFromPost(item postListItem) Video {
	shortTitle := ""
	if len(item.Desc.ShortTitle) > 0 {
		shortTitle = strings.TrimSpace(item.Desc.ShortTitle[0].ShortTitle)
	}
	description := strings.TrimSpace(item.Desc.Description)
	title := shortTitle
	if title == "" {
		title = description
	}
	if title == "" {
		title = strings.Split(description, "\n")[0]
	}
	coverURL := ""
	if len(item.Desc.Media) > 0 {
		coverURL = item.Desc.Media[0].CoverURL
		if coverURL == "" {
			coverURL = item.Desc.Media[0].ThumbURL
		}
	}
	comments := make([]map[string]any, 0)
	if len(item.CommentList) > 0 && string(item.CommentList) != "null" {
		_ = json.Unmarshal(item.CommentList, &comments)
	}
	publishedAt := ""
	if item.CreateTime > 0 {
		publishedAt = time.Unix(item.CreateTime, 0).In(time.Local).Format(time.RFC3339)
	}
	status := strconv.Itoa(item.Status)
	if item.Status == 1 {
		status = "published"
	}
	return Video{
		PlatformID:  item.ObjectID,
		Title:       title,
		ShortTitle:  shortTitle,
		Description: description,
		Status:      status,
		PublishedAt: publishedAt,
		CoverURL:    coverURL,
		Metrics: map[string]string{
			"views":     strconv.Itoa(item.ReadCount),
			"likes":     strconv.Itoa(item.LikeCount),
			"comments":  strconv.Itoa(item.CommentCount),
			"shares":    strconv.Itoa(item.ForwardCount),
			"favorites": strconv.Itoa(item.FavCount),
		},
		Comments: comments,
	}
}
