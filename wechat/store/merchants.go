// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/store/merchants
// +----------------------------------------------------------------------
package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/darkerjoe/lionrpa-workflows/wechat/internal/platform"
	"github.com/darkerjoe/lionrpa/channel"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

const merchantsInputSchema = `{
  "type": "object",
  "properties": {
    "account_id": {"type": "string", "minLength": 1}
  },
  "required": ["account_id"],
  "additionalProperties": false
}`

var (
	merchantScorePattern    = regexp.MustCompile(`店铺体验分\s*([\d.]+)`)
	merchantSalesPattern    = regexp.MustCompile(`已售\s*([\d,.]+\s*[万亿]?)`)
	merchantDurationPattern = regexp.MustCompile(`开店时长\s*([^\n]+)`)
	merchantGoodsPattern    = regexp.MustCompile(`共\s*([\d,]+)\s*条`)
	merchantBrandPattern    = regexp.MustCompile(`品牌认证\s*([^\n]*)`)
	merchantShopIDPattern   = regexp.MustCompile(`微信小店ID\s*([A-Za-z0-9_]+)`)
)

// MerchantsWorkflow reads the logged-in shop profile and goods count.
type MerchantsWorkflow struct {
	options MerchantsOptions
}

// NewMerchants builds the merchant workflow with defaults.
func NewMerchants() *MerchantsWorkflow {
	return &MerchantsWorkflow{options: DefaultMerchantsOptions()}
}

// NewMerchantsWithOptions builds the workflow from explicit options.
func NewMerchantsWithOptions(options MerchantsOptions) (*MerchantsWorkflow, error) {
	if err := options.Validate(); err != nil {
		return nil, err
	}
	return &MerchantsWorkflow{options: options}, nil
}

// Validate rejects incomplete merchant options.
func (o MerchantsOptions) Validate() error {
	if err := o.Common.Validate(); err != nil {
		return err
	}
	if o.LoginURL == "" || o.HomeURL == "" || o.ProfileURL == "" || o.BasicInfoURL == "" || o.GoodsURL == "" ||
		o.LoginCookie == "" || o.GoodsPageSize <= 0 || o.MaxGoodsPages <= 0 || o.GoodsSettle <= 0 {
		return errInvalidOptions("merchant options are incomplete")
	}
	return nil
}

// Name returns the workflow name.
func (w *MerchantsWorkflow) Name() string { return "wechat.merchants.crawl" }

// Version returns the workflow version.
func (w *MerchantsWorkflow) Version() string { return "0.4.0" }

// Description explains the workflow.
func (w *MerchantsWorkflow) Description() string {
	return "读取商家后台首页、店铺信息和商品列表，汇总店铺基础数据（只读）"
}

// Maturity marks this workflow as experimental pending real-page validation.
func (w *MerchantsWorkflow) Maturity() rpaflow.Maturity { return rpaflow.MaturityExperimental }

// Risk declares workflow risk and capabilities.
func (w *MerchantsWorkflow) Risk() rpaflow.Risk {
	return rpaflow.Risk{
		Level:        rpaflow.RiskLow,
		Capabilities: []string{"web", "store-data"},
		Description:  "只读取商家后台店铺信息和商品数量，不修改店铺数据",
	}
}

// InputSchema returns the JSON Schema for workflow input.
func (w *MerchantsWorkflow) InputSchema() json.RawMessage {
	return json.RawMessage(merchantsInputSchema)
}

type merchantsInput struct {
	AccountID string `json:"account_id"`
}

// Run reads and returns one merchant record.
func (w *MerchantsWorkflow) Run(ctx context.Context, env rpaflow.Environment, raw json.RawMessage) (rpaflow.Result, error) {
	var input merchantsInput
	if err := json.Unmarshal(raw, &input); err != nil {
		return failed(invalidInput("invalid input"))
	}
	input.AccountID = strings.TrimSpace(input.AccountID)
	if input.AccountID == "" {
		return failed(invalidInput("account_id is required"))
	}

	session, err := env.Open(ctx, w.options.Common.ChannelName, channel.OpenOptions{AccountID: input.AccountID})
	if err != nil {
		return failed(fmt.Errorf("open %s channel: %w", w.options.Common.ChannelName, err))
	}
	defer func() { _ = session.Close() }()
	page := platform.NewPage(session)

	pending, err := ensureLogin(ctx, env, page, w.options.HomeURL, w.options.LoginURL, w.options.Common, w.options.LoginCookie)
	if err != nil {
		return failed(fmt.Errorf("verify store login: %w", err))
	}
	if pending != nil {
		return rpaflow.Result{Status: rpaflow.StatusNeedsHuman, Human: pending}, nil
	}
	defer persistStoreCookies(page, w.options.Common)

	fragments := []Fragment{
		w.captureHome(ctx, page),
		w.captureProfile(ctx, page),
		w.captureBasicInfo(ctx, page),
		w.captureGoods(ctx, page),
	}
	record := map[string]any{}
	for _, fragment := range fragments {
		for key, value := range fragment.Fields {
			record[key] = value
		}
	}
	if len(record) == 0 {
		return failed(errors.New("store: merchant pages returned no data"))
	}
	completeness := merchantCompleteness(fragments)
	envelope := newEnvelope(
		"merchants",
		input.AccountID,
		w.options.ProfileURL,
		[]string{w.options.HomeURL, w.options.ProfileURL, w.options.BasicInfoURL, w.options.GoodsURL},
		len(fragments),
		[]map[string]any{record},
	)
	envelope.WorkflowVersion = w.Version()
	envelope.Fragments = fragments
	envelope.Completeness = &completeness
	data, err := json.Marshal(envelope)
	if err != nil {
		return failed(fmt.Errorf("encode output: %w", err))
	}
	return rpaflow.Result{Status: rpaflow.StatusSucceeded, Output: data}, nil
}

func (w *MerchantsWorkflow) captureHome(ctx context.Context, page *platform.Page) Fragment {
	fragment := Fragment{
		Name:       "home",
		SourceURL:  w.options.HomeURL,
		CapturedAt: time.Now().UTC(),
		Status:     PageStatusFailed,
		Fields:     map[string]any{},
	}
	if err := page.Navigate(ctx, w.options.HomeURL); err != nil {
		fragment.Error = err.Error()
		return fragment
	}
	fragment.SourceURL = page.URL(ctx)
	text, err := waitForShadowText(ctx, page, w.options.Common.ShadowHost, "店铺体验分", w.options.Common)
	if err != nil {
		fragment.Error = err.Error()
		return fragment
	}
	fragment.Status = PageStatusOK
	var missing []string
	if title := merchantTitle(ctx, page); title != "" {
		fragment.Fields["title"] = title
	} else {
		missing = append(missing, "title")
	}
	if match := merchantScorePattern.FindStringSubmatch(text); len(match) == 2 {
		fragment.Fields["experienceScore"] = strings.TrimSpace(match[1])
	} else {
		missing = append(missing, "experienceScore")
	}
	fragment.Missing = missing
	return fragment
}

func (w *MerchantsWorkflow) captureProfile(ctx context.Context, page *platform.Page) Fragment {
	fragment := Fragment{
		Name:       "shop_profile",
		SourceURL:  w.options.ProfileURL,
		CapturedAt: time.Now().UTC(),
		Status:     PageStatusFailed,
		Fields:     map[string]any{},
	}
	if err := page.Navigate(ctx, w.options.ProfileURL); err != nil {
		fragment.Error = err.Error()
		return fragment
	}
	fragment.SourceURL = page.URL(ctx)
	if _, err := waitForShadowText(ctx, page, w.options.Common.ShadowHost, "店铺体验分", w.options.Common); err != nil {
		fragment.Error = err.Error()
		return fragment
	}
	text, err := waitForShadowText(ctx, page, w.options.Common.ShadowHost, "开店时长", w.options.Common)
	if err != nil {
		fragment.Error = err.Error()
		return fragment
	}
	fragment.Status = PageStatusOK
	var missing []string
	if title := merchantTitle(ctx, page); title != "" {
		fragment.Fields["title"] = title
	} else {
		missing = append(missing, "title")
	}
	if match := merchantScorePattern.FindStringSubmatch(text); len(match) == 2 {
		fragment.Fields["experienceScore"] = strings.TrimSpace(match[1])
	} else {
		missing = append(missing, "experienceScore")
	}
	if match := merchantSalesPattern.FindStringSubmatch(text); len(match) == 2 {
		if value, ok := parseCount(match[1]); ok {
			fragment.Fields["salesVolume"] = value
		} else {
			missing = append(missing, "salesVolume")
		}
	} else {
		missing = append(missing, "salesVolume")
	}
	durationFound := false
	if match := merchantDurationPattern.FindStringSubmatch(text); len(match) == 2 {
		valueText := strings.TrimSpace(match[1])
		if value, ok := parseDurationDays(valueText); ok {
			fragment.Fields["duration"] = value
			durationFound = true
		} else if valueText != "" {
			fragment.Fields["durationText"] = valueText
			durationFound = true
		}
	}
	if !durationFound {
		missing = append(missing, "durationText")
	}
	if match := merchantBrandPattern.FindStringSubmatch(text); len(match) == 2 {
		brandText := strings.TrimSpace(match[1])
		if strings.Contains(brandText, "去申请品牌") || strings.Contains(brandText, "去认证") {
			fragment.Fields["isBrand"] = 0
		} else if strings.Contains(brandText, "已认证") {
			fragment.Fields["isBrand"] = 1
		} else {
			missing = append(missing, "isBrand")
		}
	} else {
		missing = append(missing, "isBrand")
	}
	fragment.Missing = missing
	return fragment
}

func (w *MerchantsWorkflow) captureBasicInfo(ctx context.Context, page *platform.Page) Fragment {
	fragment := Fragment{
		Name:       "basic_info",
		SourceURL:  w.options.BasicInfoURL,
		CapturedAt: time.Now().UTC(),
		Status:     PageStatusFailed,
		Fields:     map[string]any{},
	}
	if err := page.Navigate(ctx, w.options.BasicInfoURL); err != nil {
		fragment.Error = err.Error()
		return fragment
	}
	fragment.SourceURL = page.URL(ctx)
	text, err := waitForShadowText(ctx, page, w.options.Common.ShadowHost, "微信小店ID", w.options.Common)
	if err != nil {
		fragment.Error = err.Error()
		return fragment
	}
	fragment.Status = PageStatusOK
	if match := merchantShopIDPattern.FindStringSubmatch(text); len(match) == 2 {
		fragment.Fields["uid"] = strings.TrimSpace(match[1])
	} else {
		fragment.Missing = append(fragment.Missing, "uid")
	}
	rawLogo, err := page.Eval(ctx, fmt.Sprintf(`(() => {
		const host = document.querySelector(%q);
		const root = host && host.shadowRoot;
		const img = root && root.querySelector('img.meta_pic');
		return img ? (img.src || '') : '';
	})()`, w.options.Common.ShadowHost))
	if err != nil {
		fragment.Missing = append(fragment.Missing, "logo")
		return fragment
	}
	if logo, _ := rawLogo.(string); strings.TrimSpace(logo) != "" {
		fragment.Fields["logo"] = strings.TrimSpace(logo)
	} else {
		fragment.Missing = append(fragment.Missing, "logo")
	}
	return fragment
}

type goodsPageInfo struct {
	Count       string `json:"count"`
	PerPage     string `json:"perPage"`
	CurrentPage string `json:"currentPage"`
	FirstID     string `json:"firstId"`
}

type goodsRow struct {
	ID          string `json:"id"`
	TotalSales  string `json:"totalSales"`
	Evaluations string `json:"evaluations"`
}

func (w *MerchantsWorkflow) captureGoods(ctx context.Context, page *platform.Page) Fragment {
	fragment := Fragment{
		Name:       "goods_list",
		SourceURL:  w.options.GoodsURL,
		CapturedAt: time.Now().UTC(),
		Status:     PageStatusFailed,
		Fields:     map[string]any{},
	}
	if err := page.Navigate(ctx, w.options.GoodsURL); err != nil {
		fragment.Error = err.Error()
		return fragment
	}
	fragment.SourceURL = page.URL(ctx)
	if _, err := waitForShadowText(ctx, page, w.options.Common.ShadowHost, "商品列表", w.options.Common); err != nil {
		fragment.Error = err.Error()
		return fragment
	}
	var goodsText string
	goodsReadyStarted := time.Now()
	if err := waitFor(ctx, w.options.Common.UITimeout, w.options.Common.PollInterval, func() (bool, error) {
		text, err := shadowBodyText(ctx, page, w.options.Common.ShadowHost)
		if err != nil {
			return false, err
		}
		goodsText = text
		if match := merchantGoodsPattern.FindStringSubmatch(text); len(match) == 2 {
			if count, ok := parseCount(match[1]); ok {
				if count > 0 || time.Since(goodsReadyStarted) >= w.options.GoodsSettle {
					return true, nil
				}
			}
		}
		return false, nil
	}); err != nil {
		fragment.Error = err.Error()
		return fragment
	}
	if match := merchantGoodsPattern.FindStringSubmatch(goodsText); len(match) == 2 {
		if value, ok := parseCount(match[1]); ok {
			fragment.Fields["productCount"] = value
		}
	}
	if _, ok := fragment.Fields["productCount"]; !ok {
		fragment.Missing = append(fragment.Missing, "productCount")
	}

	selectorPresent, _, err := w.setGoodsPageSize(ctx, page)
	if err != nil {
		fragment.Error = err.Error()
		return fragment
	}
	if selectorPresent {
		if err := waitFor(ctx, w.options.Common.UITimeout, w.options.Common.PollInterval, func() (bool, error) {
			info, err := readGoodsPageInfo(ctx, page, w.options.Common.ShadowHost)
			if err != nil {
				return false, err
			}
			return strings.Contains(info.PerPage, fmt.Sprintf("%d", w.options.GoodsPageSize)), nil
		}); err != nil {
			fragment.Error = err.Error()
			return fragment
		}
	}

	info, err := readGoodsPageInfo(ctx, page, w.options.Common.ShadowHost)
	if err != nil {
		fragment.Error = err.Error()
		return fragment
	}
	productCount, _ := parseCount(info.Count)
	pageSize, _ := parseCount(strings.TrimSpace(strings.TrimSuffix(info.PerPage, "条/页")))
	if pageSize <= 0 {
		if rows, rowErr := goodsRows(ctx, page, w.options.Common.ShadowHost); rowErr == nil {
			pageSize = len(rows)
		}
	}
	if pageSize <= 0 {
		pageSize = w.options.GoodsPageSize
	}
	totalPages := 0
	if productCount > 0 {
		totalPages = (productCount + pageSize - 1) / pageSize
	}
	if totalPages > w.options.MaxGoodsPages {
		fragment.Error = fmt.Sprintf("goods pagination exceeds max_goods_pages (%d > %d)", totalPages, w.options.MaxGoodsPages)
		return fragment
	}
	if productCount == 0 {
		fragment.Status = PageStatusOK
		fragment.Fields["singleSalesVolume"] = 0
		fragment.Fields["singleEvaluation"] = 0
		return fragment
	}

	maxSales := 0
	maxEvaluation := 0
	metricFound := false
	pagesScanned := 0
	for pageNo := 1; pageNo <= totalPages; pageNo++ {
		rows, rowErr := goodsRows(ctx, page, w.options.Common.ShadowHost)
		if rowErr != nil {
			fragment.Error = rowErr.Error()
			return fragment
		}
		if len(rows) == 0 {
			fragment.Error = fmt.Sprintf("goods page %d has no rows", pageNo)
			return fragment
		}
		for _, row := range rows {
			if value, ok := parseCount(row.TotalSales); ok {
				if value > maxSales {
					maxSales = value
				}
				metricFound = true
			}
			if value, ok := parseCount(row.Evaluations); ok {
				if value > maxEvaluation {
					maxEvaluation = value
				}
				metricFound = true
			}
		}
		pagesScanned = pageNo
		if pageNo == totalPages {
			break
		}
		nextPage := pageNo + 1
		previousFirstID := info.FirstID
		if previousFirstID == "" {
			previousFirstID = rows[0].ID
		}
		if err := clickGoodsNextPage(ctx, page, w.options.Common.ShadowHost); err != nil {
			fragment.Error = err.Error()
			return fragment
		}
		if err := waitFor(ctx, w.options.Common.UITimeout, w.options.Common.PollInterval, func() (bool, error) {
			nextInfo, err := readGoodsPageInfo(ctx, page, w.options.Common.ShadowHost)
			if err != nil {
				return false, err
			}
			return nextInfo.CurrentPage == fmt.Sprintf("%d", nextPage) && nextInfo.FirstID != previousFirstID, nil
		}); err != nil {
			fragment.Error = fmt.Sprintf("goods page %d did not load: %v", nextPage, err)
			return fragment
		}
		info, err = readGoodsPageInfo(ctx, page, w.options.Common.ShadowHost)
		if err != nil {
			fragment.Error = err.Error()
			return fragment
		}
	}
	fragment.Status = PageStatusOK
	fragment.Fields["goodsPagesScanned"] = pagesScanned
	fragment.Fields["goodsPagesTotal"] = totalPages
	if metricFound {
		fragment.Fields["singleSalesVolume"] = maxSales
		fragment.Fields["singleEvaluation"] = maxEvaluation
	} else {
		fragment.Missing = append(fragment.Missing, "singleSalesVolume", "singleEvaluation")
	}
	return fragment
}

func (w *MerchantsWorkflow) setGoodsPageSize(ctx context.Context, page *platform.Page) (selectorPresent, changed bool, err error) {
	label := fmt.Sprintf("%d条/页", w.options.GoodsPageSize)
	script := `(async () => {
		const host = document.querySelector(__SHADOW_HOST__);
		const root = host && host.shadowRoot;
		if (!root) return {selector: false, changed: false};
		const wrap = root.querySelector('.history_pagination_dropdown_container');
		if (!wrap) return {selector: false, changed: false};
		const label = __PAGE_LABEL__;
		const value = wrap.querySelector('.weui-desktop-form__dropdown__value');
		if (value && (value.innerText || '').includes(label)) return {selector: true, changed: false};
		const dropdown = wrap.querySelector('.weui-desktop-form__dropdown');
		if (!dropdown) return {selector: false, changed: false};
		dropdown.click();
		await new Promise((resolve) => setTimeout(resolve, 300));
		const option = [...wrap.querySelectorAll('.weui-desktop-dropdown__list-ele')]
			.find((el) => (el.innerText || '').includes(label));
		if (!option) return {selector: true, changed: false};
		option.click();
		return {selector: true, changed: true};
	})()`
	script = strings.ReplaceAll(script, "__SHADOW_HOST__", fmt.Sprintf("%q", w.options.Common.ShadowHost))
	script = strings.ReplaceAll(script, "__PAGE_LABEL__", fmt.Sprintf("%q", label))
	result, err := decodeEval[struct {
		Selector bool `json:"selector"`
		Changed  bool `json:"changed"`
	}](ctx, page, script)
	if err != nil {
		return false, false, err
	}
	return result.Selector, result.Changed, nil
}

func readGoodsPageInfo(ctx context.Context, page *platform.Page, shadowHost string) (goodsPageInfo, error) {
	script := `(() => {
		const host = document.querySelector(__SHADOW_HOST__);
		const root = host && host.shadowRoot;
		if (!root) return {count: '', perPage: '', currentPage: '', firstId: ''};
		const body = root.querySelector('micro-app-body');
		const text = body ? (body.innerText || '') : '';
		const count = (text.match(/共\s*(\d+)\s*条/) || [])[1] || '';
		const perPage = root.querySelector('.history_pagination_dropdown_container .weui-desktop-form__dropdown__value');
		const current = root.querySelector('.weui-desktop-pagination__num_current');
		const firstRow = root.querySelector('table.weui-desktop-table__core-table tbody tr');
		const firstText = firstRow ? (firstRow.innerText || '') : '';
		const firstId = (firstText.match(/ID:\s*(\d+)/) || [])[1] || '';
		return {
			count: count,
			perPage: perPage ? (perPage.innerText || '').trim() : '',
			currentPage: current ? (current.innerText || '').trim() : '',
			firstId: firstId
		};
	})()`
	script = strings.ReplaceAll(script, "__SHADOW_HOST__", fmt.Sprintf("%q", shadowHost))
	return decodeEval[goodsPageInfo](ctx, page, script)
}

func goodsRows(ctx context.Context, page *platform.Page, shadowHost string) ([]goodsRow, error) {
	script := `(() => {
		const host = document.querySelector(__SHADOW_HOST__);
		const root = host && host.shadowRoot;
		if (!root) return [];
		const rows = [...root.querySelectorAll('table.weui-desktop-table__core-table tbody tr')];
		const value = (lines, label) => {
			const index = lines.indexOf(label);
			return index >= 0 ? (lines[index + 1] || '') : '';
		};
		return rows.map((row) => {
			const text = row.innerText || '';
			const lines = text.split('\n').map((line) => line.trim()).filter(Boolean);
			const id = (text.match(/ID:\s*(\d+)/) || [])[1] || '';
			return {
				id: id,
				totalSales: value(lines, '总销量'),
				evaluations: value(lines, '评价')
			};
		});
	})()`
	script = strings.ReplaceAll(script, "__SHADOW_HOST__", fmt.Sprintf("%q", shadowHost))
	rows, err := decodeEval[[]goodsRow](ctx, page, script)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func clickGoodsNextPage(ctx context.Context, page *platform.Page, shadowHost string) error {
	script := `(() => {
		const host = document.querySelector(__SHADOW_HOST__);
		const root = host && host.shadowRoot;
		if (!root) return false;
		const next = [...root.querySelectorAll('.weui-desktop-pagination__nav a')]
			.find((el) => (el.innerText || '').trim() === '下一页');
		if (!next) return false;
		next.click();
		return true;
	})()`
	script = strings.ReplaceAll(script, "__SHADOW_HOST__", fmt.Sprintf("%q", shadowHost))
	value, err := page.Eval(ctx, script)
	if err != nil {
		return err
	}
	if ok, _ := value.(bool); !ok {
		return errors.New("store: goods next-page control not found")
	}
	return nil
}

func merchantCompleteness(fragments []Fragment) Completeness {
	required := []string{"home", "shop_profile", "basic_info", "goods_list"}
	succeeded := make([]string, 0, len(required))
	missing := make([]string, 0, len(required))
	byName := make(map[string]Fragment, len(fragments))
	for _, fragment := range fragments {
		byName[fragment.Name] = fragment
	}
	for _, name := range required {
		if fragment, ok := byName[name]; ok && fragment.Status == PageStatusOK {
			succeeded = append(succeeded, name)
		} else {
			missing = append(missing, name)
		}
	}
	return Completeness{
		Required:  required,
		Succeeded: succeeded,
		Missing:   missing,
		Complete:  len(missing) == 0,
	}
}

func merchantTitle(ctx context.Context, page *platform.Page) string {
	raw, err := page.Eval(ctx, `(() => {
		const el = document.querySelector('.shop-info-popover .max-two-line') ||
			document.querySelector('.shop-info-popover .name');
		return el ? (el.innerText || el.textContent || '').trim() : '';
	})()`)
	if err != nil {
		return ""
	}
	title, _ := raw.(string)
	return strings.TrimSpace(title)
}
