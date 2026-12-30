// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/store/common
// +----------------------------------------------------------------------
package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/darkerjoe/lionrpa-workflows/wechat/internal/platform"
	"github.com/darkerjoe/lionrpa/human"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

const schemaVersion = "v0.2"

// Envelope is the common read-only store data output.
type Envelope struct {
	Source          string           `json:"source"`
	DataType        string           `json:"data_type"`
	SourceURL       string           `json:"source_url"`
	SourceURLs      []string         `json:"source_urls,omitempty"`
	AccountID       string           `json:"account_id"`
	CapturedAt      time.Time        `json:"captured_at"`
	SchemaVersion   string           `json:"schema_version"`
	CaptureID       string           `json:"capture_id"`
	WorkflowVersion string           `json:"workflow_version,omitempty"`
	PageCount       int              `json:"page_count"`
	Period          string           `json:"period,omitempty"`
	PeriodStart     string           `json:"period_start,omitempty"`
	PeriodEnd       string           `json:"period_end,omitempty"`
	VisibleCount    int              `json:"visible_count,omitempty"`
	TotalCount      int              `json:"total_count,omitempty"`
	Truncated       bool             `json:"truncated,omitempty"`
	Fragments       []Fragment       `json:"fragments,omitempty"`
	Completeness    *Completeness    `json:"completeness,omitempty"`
	Records         []map[string]any `json:"records"`
}

// PageStatus is the outcome of one page fragment.
type PageStatus string

const (
	PageStatusOK     PageStatus = "ok"
	PageStatusFailed PageStatus = "failed"
)

// Fragment is one page-level extraction unit used to assemble a record.
type Fragment struct {
	Name       string         `json:"name"`
	SourceURL  string         `json:"source_url"`
	CapturedAt time.Time      `json:"captured_at"`
	Status     PageStatus     `json:"status"`
	Fields     map[string]any `json:"fields"`
	Missing    []string       `json:"missing,omitempty"`
	Error      string         `json:"error,omitempty"`
}

// Completeness reports which required page fragments contributed to a record.
type Completeness struct {
	Required  []string `json:"required"`
	Succeeded []string `json:"succeeded"`
	Missing   []string `json:"missing"`
	Complete  bool     `json:"complete"`
}

func newCaptureID() string {
	var buffer [16]byte
	if _, err := rand.Read(buffer[:]); err != nil {
		return fmt.Sprintf("cap-%d", time.Now().UnixNano())
	}
	return "cap-" + hex.EncodeToString(buffer[:])
}

func newEnvelope(dataType, accountID, sourceURL string, sourceURLs []string, pageCount int, records []map[string]any) Envelope {
	if records == nil {
		records = []map[string]any{}
	}
	return Envelope{
		Source:        "rpa",
		DataType:      dataType,
		SourceURL:     sourceURL,
		SourceURLs:    sourceURLs,
		AccountID:     accountID,
		CapturedAt:    time.Now().UTC(),
		SchemaVersion: schemaVersion,
		CaptureID:     newCaptureID(),
		PageCount:     pageCount,
		Records:       records,
	}
}

func errInvalidOptions(message string) error {
	return fmt.Errorf("store: %s", message)
}

func invalidInput(message string) error {
	return fmt.Errorf("store: %s", message)
}

func loginCheck(cookieName string) func(context.Context, *platform.Page) bool {
	cookiePrefix := cookieName + "="
	return func(ctx context.Context, page *platform.Page) bool {
		raw, err := page.Eval(ctx, fmt.Sprintf(`(() => {
			const cookies = document.cookie || '';
			if (!cookies.includes(%q)) return false;
			const text = (document.body && document.body.innerText) || '';
			if (text.includes('登录超时') || text.includes('请重新登录')) return false;
			const host = document.querySelector('micro-app');
			const body = host && host.shadowRoot && host.shadowRoot.querySelector('micro-app-body');
			return !!(body && (body.innerText || '').trim().length > 0);
		})()`, cookiePrefix))
		if err != nil {
			return false
		}
		ok, _ := raw.(bool)
		return ok
	}
}

func ensureLogin(
	ctx context.Context,
	env rpaflow.Environment,
	page *platform.Page,
	homeURL, loginURL string,
	common CommonOptions,
	cookieName string,
) (*human.Request, error) {
	return platform.EnsureLoggedIn(ctx, env, page, platform.LoginOptions{
		HomeURL:      homeURL,
		LoginURL:     loginURL,
		UITimeout:    common.UITimeout,
		LoginWait:    common.LoginWait,
		PollInterval: common.PollInterval,
		CheckLogin:   loginCheck(cookieName),
	})
}

// persistStoreCookies is best-effort: it extends login-cookie expiry before the
// browser session closes, so the persistent Profile survives the next run even
// though the platform issues session cookies.
func persistStoreCookies(page *platform.Page, common CommonOptions) {
	if page == nil || common.CookiePersistTTL <= 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = page.PersistCookies(ctx, nil, common.CookiePersistTTL)
}

type agencyIdentity struct {
	UID   string `json:"uid"`
	Title string `json:"title"`
}

func readAgencyIdentity(ctx context.Context, page *platform.Page) (agencyIdentity, error) {
	return decodeEval[agencyIdentity](ctx, page, `(() => ({
		uid: window.__INITIAL_STATE__?.userInfo?.appid || '',
		title: window.__INITIAL_STATE__?.accountInfo?.nickName || ''
	}))()`)
}

func waitFor(ctx context.Context, timeout, interval time.Duration, check func() (bool, error)) error {
	if interval <= 0 {
		interval = 500 * time.Millisecond
	}
	deadline := time.Now().Add(timeout)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		ok, err := check()
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
		if time.Now().After(deadline) {
			return errors.New("store: page did not become ready")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
		}
	}
}

func shadowBodyText(ctx context.Context, page *platform.Page, shadowHost string) (string, error) {
	raw, err := page.Eval(ctx, fmt.Sprintf(`(() => {
		const host = document.querySelector(%q);
		const root = host && host.shadowRoot;
		const body = root && root.querySelector('micro-app-body');
		return body ? (body.innerText || '') : '';
	})()`, shadowHost))
	if err != nil {
		return "", err
	}
	text, _ := raw.(string)
	return text, nil
}

func waitForShadowText(ctx context.Context, page *platform.Page, shadowHost, marker string, common CommonOptions) (string, error) {
	var final string
	err := waitFor(ctx, common.UITimeout, common.PollInterval, func() (bool, error) {
		text, err := shadowBodyText(ctx, page, shadowHost)
		if err != nil {
			return false, err
		}
		final = text
		return strings.Contains(text, marker), nil
	})
	if err != nil {
		return final, err
	}
	return final, nil
}

func shadowTabActive(ctx context.Context, page *platform.Page, shadowHost, label string) bool {
	raw, err := page.Eval(ctx, fmt.Sprintf(`(() => {
		const host = document.querySelector(%q);
		const root = host && host.shadowRoot;
		if (!root) return false;
		return [...root.querySelectorAll('.weui-desktop-tab__nav_current')]
			.some((el) => ((el.innerText || el.textContent || '').trim() === %q));
	})()`, shadowHost, label))
	if err != nil {
		return false
	}
	ok, _ := raw.(bool)
	return ok
}

func clickShadowTab(ctx context.Context, page *platform.Page, shadowHost, label string) (bool, error) {
	raw, err := page.Eval(ctx, fmt.Sprintf(`(() => {
		const host = document.querySelector(%q);
		const root = host && host.shadowRoot;
		if (!root) return false;
		const tabs = [...root.querySelectorAll('li')];
		const tab = tabs.find((el) => ((el.innerText || el.textContent || '').trim() === %q)) ||
			tabs.find((el) => ((el.innerText || el.textContent || '').includes(%q)));
		if (!tab) return false;
		const anchor = tab.querySelector('a');
		if (anchor) anchor.click(); else tab.click();
		return true;
	})()`, shadowHost, label, label))
	if err != nil {
		return false, err
	}
	ok, _ := raw.(bool)
	return ok, nil
}

func selectShadowTab(ctx context.Context, page *platform.Page, shadowHost, label string, common CommonOptions) error {
	if shadowTabActive(ctx, page, shadowHost, label) {
		return nil
	}
	ok, err := clickShadowTab(ctx, page, shadowHost, label)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("store: tab %q not found", label)
	}
	err = waitFor(ctx, common.UITimeout, common.PollInterval, func() (bool, error) {
		return shadowTabActive(ctx, page, shadowHost, label), nil
	})
	if err != nil {
		return fmt.Errorf("store: tab %q did not become active: %w", label, err)
	}
	return nil
}

func pageTitle(ctx context.Context, page *platform.Page) string {
	raw, err := page.Eval(ctx, `(() => {
		const el = document.querySelector('.account-alias') || document.querySelector('.name');
		return el ? (el.innerText || el.textContent || '').trim() : '';
	})()`)
	if err != nil {
		return ""
	}
	title, _ := raw.(string)
	return strings.TrimSpace(title)
}

func decodeEval[T any](ctx context.Context, page *platform.Page, script string) (T, error) {
	var zero T
	value, err := page.Eval(ctx, script)
	if err != nil {
		return zero, err
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return zero, fmt.Errorf("store: encode eval result: %w", err)
	}
	var out T
	if err := json.Unmarshal(encoded, &out); err != nil {
		return zero, fmt.Errorf("store: decode eval result: %w", err)
	}
	return out, nil
}

func parseNumber(value string) (float64, bool) {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "￥")
	value = strings.TrimPrefix(value, "¥")
	value = strings.ReplaceAll(value, ",", "")
	value = strings.TrimSuffix(value, "%")
	value = strings.TrimSuffix(value, "+")
	value = strings.TrimSpace(value)
	multiplier := 1.0
	switch {
	case strings.HasSuffix(value, "万"):
		multiplier = 10000
		value = strings.TrimSuffix(value, "万")
	case strings.HasSuffix(value, "亿"):
		multiplier = 100000000
		value = strings.TrimSuffix(value, "亿")
	}
	value = strings.TrimSpace(value)
	if value == "" || value == "-" || value == "--" {
		return 0, false
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return 0, false
	}
	return parsed * multiplier, true
}

func parseCount(value string) (int, bool) {
	parsed, ok := parseNumber(value)
	if !ok {
		return 0, false
	}
	return int(math.Round(parsed)), true
}

func parseDurationDays(value string) (int, bool) {
	if days, ok := parseCount(value); ok {
		return days, true
	}
	match := durationDaysPattern.FindStringSubmatch(value)
	if len(match) != 2 {
		return 0, false
	}
	return parseCount(match[1])
}

func leaderMetricLabels() map[string]string {
	return map[string]string{
		"动销GMV":      "dsGMV",
		"动销达人数":      "dsSales",
		"动销机构数":      "dsAgency",
		"动销商品数":      "dsProduct",
		"动销商家数":      "dsMerchant",
		"动销订单数":      "dsOrder",
		"新增合作商家数":    "addMerchants",
		"新增合作商品数":    "addProducts",
		"已购运费险动销订单数": "pfison",
		"预估服务费":      "coverCharge",
	}
}

func parseLeaderMetrics(text string) map[string]any {
	records := map[string]any{}
	section := text
	if index := strings.Index(section, "出单商品"); index >= 0 {
		section = section[:index]
	}
	lines := strings.Split(section, "\n")
	cleaned := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			cleaned = append(cleaned, line)
		}
	}
	for label, field := range leaderMetricLabels() {
		for i, line := range cleaned {
			if line != label {
				continue
			}
			if i+1 >= len(cleaned) {
				break
			}
			next := cleaned[i+1]
			if next == "环比" {
				break
			}
			if value, ok := parseNumber(next); ok {
				records[field] = value
			}
			break
		}
	}
	return records
}

var (
	periodRangePattern  = regexp.MustCompile(`当前展示数据为\s*(\d{4}-\d{2}-\d{2})\s*至\s*(\d{4}-\d{2}-\d{2})`)
	durationDaysPattern = regexp.MustCompile(`(\d+)\s*天`)
)

func parsePeriodRange(text string) (string, string) {
	match := periodRangePattern.FindStringSubmatch(text)
	if len(match) != 3 {
		return "", ""
	}
	return match[1], match[2]
}

func trimItems[T any](items []T, limit int) ([]T, bool) {
	if limit <= 0 || len(items) <= limit {
		return items, false
	}
	return items[:limit], true
}
