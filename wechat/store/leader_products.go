// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/store/leader_products
// +----------------------------------------------------------------------
package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/darkerjoe/lionrpa-workflows/wechat/internal/platform"
	"github.com/darkerjoe/lionrpa/channel"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

const leaderProductsInputSchema = `{
  "type": "object",
  "properties": {
    "account_id": {"type": "string", "minLength": 1},
    "max_items": {"type": "integer", "minimum": 1}
  },
  "required": ["account_id"],
  "additionalProperties": false
}`

// LeaderProductsWorkflow reads the 商家供货 target-goods list.
type LeaderProductsWorkflow struct {
	options LeaderProductsOptions
}

// NewLeaderProducts builds the target-goods workflow with defaults.
func NewLeaderProducts() *LeaderProductsWorkflow {
	return &LeaderProductsWorkflow{options: DefaultLeaderProductsOptions()}
}

// NewLeaderProductsWithOptions builds the workflow from explicit options.
func NewLeaderProductsWithOptions(options LeaderProductsOptions) (*LeaderProductsWorkflow, error) {
	if err := options.Validate(); err != nil {
		return nil, err
	}
	return &LeaderProductsWorkflow{options: options}, nil
}

// Validate rejects incomplete leader-product options.
func (o LeaderProductsOptions) Validate() error {
	if err := o.Common.Validate(); err != nil {
		return err
	}
	if o.LoginURL == "" || o.DataURL == "" || o.SupplyTabLabel == "" || o.LoginCookie == "" ||
		o.DefaultMaxItems <= 0 || o.MaxAllowedItems <= 0 || o.DefaultMaxItems > o.MaxAllowedItems {
		return errInvalidOptions("leader_products options are incomplete")
	}
	return nil
}

// Name returns the workflow name.
func (w *LeaderProductsWorkflow) Name() string { return "wechat.leader_products.crawl" }

// Version returns the workflow version.
func (w *LeaderProductsWorkflow) Version() string { return "0.1.1" }

// Description explains the workflow.
func (w *LeaderProductsWorkflow) Description() string {
	return "读取团长后台定向商品页的商家供货列表（只读）"
}

// Maturity marks this workflow as experimental pending real-page validation.
func (w *LeaderProductsWorkflow) Maturity() rpaflow.Maturity { return rpaflow.MaturityExperimental }

// Risk declares workflow risk and capabilities.
func (w *LeaderProductsWorkflow) Risk() rpaflow.Risk {
	return rpaflow.Risk{
		Level:        rpaflow.RiskLow,
		Capabilities: []string{"web", "store-data"},
		Description:  "只读取定向商品页的商家供货列表，不添加商品、不联系商家",
	}
}

// InputSchema returns the JSON Schema for workflow input.
func (w *LeaderProductsWorkflow) InputSchema() json.RawMessage {
	return json.RawMessage(leaderProductsInputSchema)
}

type leaderProductsInput struct {
	AccountID string `json:"account_id"`
	MaxItems  *int   `json:"max_items,omitempty"`
}

// Run reads and returns visible 商家供货 rows.
func (w *LeaderProductsWorkflow) Run(ctx context.Context, env rpaflow.Environment, raw json.RawMessage) (rpaflow.Result, error) {
	var input leaderProductsInput
	if err := json.Unmarshal(raw, &input); err != nil {
		return failed(invalidInput("invalid input"))
	}
	input.AccountID = strings.TrimSpace(input.AccountID)
	if input.AccountID == "" {
		return failed(invalidInput("account_id is required"))
	}
	maxItems := w.options.DefaultMaxItems
	if input.MaxItems != nil {
		maxItems = *input.MaxItems
	}
	if maxItems < 1 || maxItems > w.options.MaxAllowedItems {
		return failed(invalidInput(fmt.Sprintf("max_items must be between 1 and %d", w.options.MaxAllowedItems)))
	}

	session, err := env.Open(ctx, w.options.Common.ChannelName, channel.OpenOptions{AccountID: input.AccountID})
	if err != nil {
		return failed(fmt.Errorf("open %s channel: %w", w.options.Common.ChannelName, err))
	}
	defer func() { _ = session.Close() }()
	page := platform.NewPage(session)

	pending, err := ensureLogin(ctx, env, page, w.options.DataURL, w.options.LoginURL, w.options.Common, w.options.LoginCookie)
	if err != nil {
		return failed(fmt.Errorf("verify store login: %w", err))
	}
	if pending != nil {
		return rpaflow.Result{Status: rpaflow.StatusNeedsHuman, Human: pending}, nil
	}
	defer persistStoreCookies(page, w.options.Common)
	if err := page.Navigate(ctx, w.options.DataURL); err != nil {
		return failed(fmt.Errorf("open target-goods: %w", err))
	}
	if _, err := waitForShadowText(ctx, page, w.options.Common.ShadowHost, w.options.SupplyTabLabel, w.options.Common); err != nil {
		return failed(fmt.Errorf("target-goods page did not load: %w", err))
	}
	if err := selectShadowTab(ctx, page, w.options.Common.ShadowHost, w.options.SupplyTabLabel, w.options.Common); err != nil {
		return failed(err)
	}
	if w.options.Common.PollInterval > 0 {
		time.Sleep(2 * w.options.Common.PollInterval)
	}
	if _, err := waitForShadowText(ctx, page, w.options.Common.ShadowHost, "月销量", w.options.Common); err != nil {
		return failed(fmt.Errorf("target-goods table did not load: %w", err))
	}

	items, err := decodeEval[[]map[string]any](ctx, page, productRowsScript(w.options.Common.ShadowHost))
	if err != nil {
		return failed(fmt.Errorf("read target-goods table: %w", err))
	}
	visible := len(items)
	items, truncated := trimItems(items, maxItems)
	envelope := newEnvelope("leader_products", input.AccountID, w.options.DataURL, nil, 1, items)
	envelope.WorkflowVersion = w.Version()
	envelope.VisibleCount = visible
	envelope.Truncated = truncated
	data, err := json.Marshal(envelope)
	if err != nil {
		return failed(fmt.Errorf("encode output: %w", err))
	}
	return rpaflow.Result{Status: rpaflow.StatusSucceeded, Output: data}, nil
}

func productRowsScript(shadowHost string) string {
	script := `(() => {
		const host = document.querySelector(__SHADOW_HOST__);
		const root = host && host.shadowRoot;
		if (!root) return [];
		const table = root.querySelector('table.weui-desktop-table__core-table');
		if (!table) return [];
		const rows = [...table.querySelectorAll('tbody tr')];
		const clean = (value) => (value || '').trim();
		const number = (value) => {
			const parsed = Number(String(value || '').replace(/[,￥¥%]/g, ''));
			return Number.isFinite(parsed) ? parsed : null;
		};
		return rows.map((row) => {
			const cells = [...row.querySelectorAll('td')];
			if (cells.length < 4) return null;
			const goodsCell = cells[0];
			const titleEl = goodsCell.querySelector('.goods-title');
			const imgEl = goodsCell.querySelector('.goods-img');
			const lines = (goodsCell.innerText || '').split('\n').map(clean).filter(Boolean);
			const title = clean(titleEl && (titleEl.getAttribute('title') || titleEl.innerText || titleEl.textContent)) ||
				lines[0] || '';
			const priceLine = lines.find((line) => line.startsWith('¥'));
			const priceIndex = lines.findIndex((line) => line.startsWith('¥'));
			const merchantName = priceIndex >= 0 ? (lines[priceIndex + 1] || '') : '';
			const salesText = lines.find((line) => line.startsWith('已售卖')) || '';
			const promotionLine = lines.find((line) => line.startsWith('推广时间')) || '';
			const promotionTime = promotionLine.replace(/^推广时间\s*/, '');
			const codeLine = lines.find((line) => line.startsWith('商品编码')) || '';
			const codeMatches = codeLine.match(/\d+/);
			const uid = codeMatches ? codeMatches[0] : '';
			const salesMatches = salesText.match(/已售卖\s*([\d,]+)/);
			const imageMatch = imgEl && imgEl.style.backgroundImage
				? imgEl.style.backgroundImage.match(/url\(["']?(.*?)["']?\)/)
				: null;
			const imageUrl = imageMatch ? imageMatch[1] : '';
			const tags = [...goodsCell.querySelectorAll('.guarantee-flag')]
				.map((el) => clean(el.innerText || el.textContent))
				.filter(Boolean);
			const commissionText = cells[1].innerText || '';
			const serviceText = cells[2].innerText || '';
			const commissionRateMatch = commissionText.match(/(?:佣金率\s*)?([\d.]+%)/);
			const commissionRate = commissionRateMatch ? commissionRateMatch[1] : '';
			const commissionMode = (commissionText.split('\n').map(clean).find(Boolean) || '');
			const serviceRateMatch = serviceText.match(/([\d.]+%)/);
			const serviceRate = serviceRateMatch ? serviceRateMatch[1] : '';
			const serviceFeeMatch = serviceText.match(/预估服务费\s*¥\s*([\d,.]+)/);
			const serviceFee = serviceFeeMatch ? number(serviceFeeMatch[1]) : null;
			const monthlySales = clean(cells[3].innerText || '');
			const record = {uid, title};
			if (imageUrl) record.imageUrl = imageUrl;
			if (priceLine) {
				const price = number(priceLine.replace(/^¥\s*/, ''));
				if (price !== null) record.price = price;
			}
			if (merchantName) record.merchantName = merchantName;
			if (salesText) record.salesText = salesText;
			if (salesMatches) {
				const salesVolume = number(salesMatches[1]);
				if (salesVolume !== null) record.salesVolume = salesVolume;
			}
			if (promotionTime) record.promotionTime = promotionTime;
			if (commissionMode) record.commissionMode = commissionMode;
			if (commissionRate) record.commissionRate = commissionRate;
			const commissionType = commissionMode.includes('机构') || commissionMode.includes('团长') ? '2' :
				commissionMode.includes('商家') ? '1' : '';
			if (commissionType) record.commissionType = commissionType;
			if (serviceRate) record.serviceFeeRate = serviceRate;
			if (serviceFee !== null) record.estimatedServiceFee = serviceFee;
			if (monthlySales) record.monthlySales = monthlySales;
			if (tags.length) record.tags = tags;
			return record;
		}).filter(Boolean);
	})()`
	return strings.ReplaceAll(script, "__SHADOW_HOST__", fmt.Sprintf("%q", shadowHost))
}
