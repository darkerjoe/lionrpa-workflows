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
	"fmt"
	"regexp"
	"strings"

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
func (w *MerchantsWorkflow) Version() string { return "0.1.0" }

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

	if err := page.Navigate(ctx, w.options.HomeURL); err != nil {
		return failed(fmt.Errorf("open merchant home: %w", err))
	}
	if _, err := waitForShadowText(ctx, page, w.options.Common.ShadowHost, "店铺体验分", w.options.Common); err != nil {
		return failed(fmt.Errorf("merchant home did not load: %w", err))
	}

	if err := page.Navigate(ctx, w.options.ProfileURL); err != nil {
		return failed(fmt.Errorf("open merchant profile: %w", err))
	}
	if _, err := waitForShadowText(ctx, page, w.options.Common.ShadowHost, "店铺体验分", w.options.Common); err != nil {
		return failed(fmt.Errorf("merchant profile did not load: %w", err))
	}
	profileText, err := waitForShadowText(ctx, page, w.options.Common.ShadowHost, "开店时长", w.options.Common)
	if err != nil {
		return failed(fmt.Errorf("merchant profile details did not load: %w", err))
	}

	record := map[string]any{}
	if title := merchantTitle(ctx, page); title != "" {
		record["title"] = title
	}
	if match := merchantScorePattern.FindStringSubmatch(profileText); len(match) == 2 {
		record["experienceScore"] = strings.TrimSpace(match[1])
	}
	if match := merchantSalesPattern.FindStringSubmatch(profileText); len(match) == 2 {
		if value, ok := parseCount(match[1]); ok {
			record["salesVolume"] = value
		}
	}
	if match := merchantDurationPattern.FindStringSubmatch(profileText); len(match) == 2 {
		text := strings.TrimSpace(match[1])
		if value, ok := parseCount(text); ok {
			record["duration"] = value
		} else if text != "" {
			record["durationText"] = text
		}
	}
	if match := merchantBrandPattern.FindStringSubmatch(profileText); len(match) == 2 {
		brandText := strings.TrimSpace(match[1])
		if strings.Contains(brandText, "去申请品牌") || strings.Contains(brandText, "去认证") {
			record["isBrand"] = 0
		} else if strings.Contains(brandText, "已认证") {
			record["isBrand"] = 1
		}
	}

	if err := page.Navigate(ctx, w.options.GoodsURL); err != nil {
		return failed(fmt.Errorf("open merchant goods list: %w", err))
	}
	goodsText, err := waitForShadowText(ctx, page, w.options.Common.ShadowHost, "商品列表", w.options.Common)
	if err != nil {
		return failed(fmt.Errorf("merchant goods list did not load: %w", err))
	}
	if match := merchantGoodsPattern.FindStringSubmatch(goodsText); len(match) == 2 {
		if value, ok := parseCount(match[1]); ok {
			record["productCount"] = value
		}
	}

	envelope := newEnvelope(
		"merchants",
		input.AccountID,
		w.options.ProfileURL,
		[]string{w.options.HomeURL, w.options.ProfileURL, w.options.GoodsURL},
		3,
		[]map[string]any{record},
	)
	data, err := json.Marshal(envelope)
	if err != nil {
		return failed(fmt.Errorf("encode output: %w", err))
	}
	return rpaflow.Result{Status: rpaflow.StatusSucceeded, Output: data}, nil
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
