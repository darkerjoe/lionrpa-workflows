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
	merchantSalesPattern    = regexp.MustCompile(`已售\s*([\d,]+)`)
	merchantDurationPattern = regexp.MustCompile(`开店时长\s*([^\n]+)`)
	merchantGoodsPattern    = regexp.MustCompile(`共\s*([\d,]+)\s*条`)
	merchantBrandPattern    = regexp.MustCompile(`品牌认证\s*([^\n]*)`)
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
	if o.LoginURL == "" || o.HomeURL == "" || o.ProfileURL == "" || o.GoodsURL == "" || o.LoginCookie == "" {
		return errInvalidOptions("merchant options are incomplete")
	}
	return nil
}

// Name returns the workflow name.
func (w *MerchantsWorkflow) Name() string { return "wechat.merchants.crawl" }

// Version returns the workflow version.
func (w *MerchantsWorkflow) Version() string { return "0.2.0" }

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

	fragments := []Fragment{
		w.captureHome(ctx, page),
		w.captureProfile(ctx, page),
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
		[]string{w.options.HomeURL, w.options.ProfileURL, w.options.GoodsURL},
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
	err := waitFor(ctx, w.options.Common.UITimeout, w.options.Common.PollInterval, func() (bool, error) {
		text, err := shadowBodyText(ctx, page, w.options.Common.ShadowHost)
		if err != nil {
			return false, err
		}
		goodsText = text
		if match := merchantGoodsPattern.FindStringSubmatch(text); len(match) == 2 {
			if count, ok := parseCount(match[1]); ok && (count > 0 || strings.Contains(text, "暂无数据")) {
				return true, nil
			}
		}
		return false, nil
	})
	if err != nil {
		fragment.Error = err.Error()
		return fragment
	}
	fragment.Status = PageStatusOK
	if match := merchantGoodsPattern.FindStringSubmatch(goodsText); len(match) == 2 {
		if value, ok := parseCount(match[1]); ok {
			fragment.Fields["productCount"] = value
		}
	}
	if _, ok := fragment.Fields["productCount"]; !ok {
		fragment.Missing = append(fragment.Missing, "productCount")
	}
	return fragment
}

func merchantCompleteness(fragments []Fragment) Completeness {
	required := []string{"home", "shop_profile", "goods_list"}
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
