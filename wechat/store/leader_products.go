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
		o.ListPath == "" || o.ExclusiveSource < 1 || o.CredentialCookie == "" || o.CredentialHeader == "" ||
		o.MaxPages <= 0 || o.DefaultMaxItems <= 0 || o.MaxAllowedItems <= 0 || o.DefaultMaxItems > o.MaxAllowedItems {
		return errInvalidOptions("leader_products options are incomplete")
	}
	return nil
}

// Name returns the workflow name.
func (w *LeaderProductsWorkflow) Name() string { return "wechat.leader_products.crawl" }

// Version returns the workflow version.
func (w *LeaderProductsWorkflow) Version() string { return "0.3.0" }

// Description explains the workflow.
func (w *LeaderProductsWorkflow) Description() string {
	return "读取团长后台定向商品页的商家供货列表（只读，支持分页）"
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

// Run reads and returns all 商家供货 rows up to max_items.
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
	identity, _ := readAgencyIdentity(ctx, page)

	items := make([]leaderProductAPIItem, 0)
	pageContext := ""
	pages := 0
	total := 0
	for pages < w.options.MaxPages {
		pageResult, err := fetchLeaderProductPage(ctx, page, w.options, pageContext)
		if err != nil {
			return failed(fmt.Errorf("read target-goods page %d: %w", pages+1, err))
		}
		if pageResult.Code != 0 {
			return failed(fmt.Errorf("store: target-goods API code %d: %s", pageResult.Code, pageResult.Msg))
		}
		pages++
		if pageResult.PageContextResp.Total > total {
			total = pageResult.PageContextResp.Total
		}
		items = append(items, pageResult.ExclusiveSpuItems...)
		if len(items) >= maxItems {
			break
		}
		next := strings.TrimSpace(pageResult.PageContextResp.PageContext)
		if pageResult.PageContextResp.IsLastPage || next == "" || next == pageContext {
			break
		}
		pageContext = next
	}

	visible := len(items)
	records := make([]map[string]any, 0, len(items))
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		record := mapLeaderProduct(item)
		if identity.UID != "" {
			record["leaderId"] = identity.UID
		}
		uid, _ := record["uid"].(string)
		if uid != "" {
			if seen[uid] {
				continue
			}
			seen[uid] = true
		}
		records = append(records, record)
	}
	records, trimmed := trimItems(records, maxItems)
	truncated := trimmed || total > visible || pages >= w.options.MaxPages
	envelope := newEnvelope("leader_products", input.AccountID, w.options.DataURL, nil, pages, records)
	envelope.WorkflowVersion = w.Version()
	envelope.VisibleCount = visible
	envelope.TotalCount = total
	envelope.Truncated = truncated
	data, err := json.Marshal(envelope)
	if err != nil {
		return failed(fmt.Errorf("encode output: %w", err))
	}
	return rpaflow.Result{Status: rpaflow.StatusSucceeded, Output: data}, nil
}

type leaderProductAPIItem struct {
	SPU struct {
		ID                   string `json:"id"`
		HeadSupplierSpuID    string `json:"headSupplierSpuId"`
		Name                 string `json:"name"`
		Icon                 string `json:"icon"`
		HeadSupplierItemLink string `json:"headSupplierItemLink"`
		IsHotBrandProduct    int    `json:"isHotBrandProduct"`
		IsBrandGoodProduct   int    `json:"isBrandGoodProduct"`
		Price                struct {
			SellingPrice int64 `json:"sellingPrice"`
		} `json:"price"`
		Sales struct {
			MonthlySales        int64 `json:"monthlySales"`
			CumulativeSales     int64 `json:"cumulativeSales"`
			GoodEvaluationRatio int64 `json:"goodEvaluationRatio"`
		} `json:"sales"`
	} `json:"spu"`
	Promote struct {
		Commission struct {
			CommissionRate        int64 `json:"commissionRate"`
			Commission            int64 `json:"commission"`
			CommissionType        int   `json:"commissionType"`
			NormalCommissionRatio int64 `json:"normalCommissionRatio"`
		} `json:"commission"`
		ServiceFee struct {
			ServiceFeeRate int64 `json:"serviceFeeRate"`
			ServiceFee     int64 `json:"serviceFee"`
		} `json:"serviceFee"`
		FinderCount int    `json:"finderCount"`
		StartTime   string `json:"startTime"`
		EndTime     string `json:"endTime"`
	} `json:"promote"`
	Shop struct {
		Name              string `json:"name"`
		Icon              string `json:"icon"`
		AppID             string `json:"appid"`
		ShopScore         int64  `json:"shopScore"`
		ServiceGuarantees []struct {
			Desc string `json:"desc"`
			Flag string `json:"flag"`
		} `json:"serviceGuarantees"`
	} `json:"shop"`
	HeadSupplier struct {
		Name  string `json:"name"`
		AppID string `json:"appid"`
	} `json:"headSupplier"`
}

type leaderProductPageResult struct {
	Error             string                 `json:"error"`
	Code              int                    `json:"code"`
	Msg               string                 `json:"msg"`
	ExclusiveSpuItems []leaderProductAPIItem `json:"exclusiveSpuItems"`
	PageContextResp   struct {
		Total       int    `json:"total"`
		IsLastPage  bool   `json:"isLastPage"`
		PageContext string `json:"pageContext"`
	} `json:"pageContextResp"`
}

func fetchLeaderProductPage(
	ctx context.Context,
	page *platform.Page,
	options LeaderProductsOptions,
	pageContext string,
) (leaderProductPageResult, error) {
	listCondition := map[string]any{
		"category":    map[string]any{},
		"spuItemSort": map[string]any{},
	}
	if pageContext != "" {
		listCondition["pageContext"] = pageContext
	}
	body := map[string]any{
		"keyword":            "",
		"listCondition":      listCondition,
		"exclusiveSpuSource": options.ExclusiveSource,
	}
	rawBody, err := json.Marshal(body)
	if err != nil {
		return leaderProductPageResult{}, err
	}
	script := `(async () => {
		const cookieName = __COOKIE__;
		const headerName = __HEADER__;
		const path = __PATH__;
		const body = JSON.parse(__BODY__);
		const entry = (document.cookie || '').split('; ').find((item) => item.startsWith(cookieName + '='));
		const token = entry ? entry.slice(cookieName.length + 1) : '';
		if (!token) return {error: 'credential cookie not found'};
		const response = await fetch(path, {
			method: 'POST',
			credentials: 'include',
			headers: {[headerName]: token, 'Content-Type': 'application/json', Accept: 'application/json'},
			body: JSON.stringify(body)
		});
		if (!response.ok) return {error: 'HTTP ' + response.status};
		return await response.json();
	})()`
	script = strings.ReplaceAll(script, "__COOKIE__", fmt.Sprintf("%q", options.CredentialCookie))
	script = strings.ReplaceAll(script, "__HEADER__", fmt.Sprintf("%q", options.CredentialHeader))
	script = strings.ReplaceAll(script, "__PATH__", fmt.Sprintf("%q", options.ListPath))
	script = strings.ReplaceAll(script, "__BODY__", fmt.Sprintf("%q", string(rawBody)))
	result, err := decodeEval[leaderProductPageResult](ctx, page, script)
	if err != nil {
		return leaderProductPageResult{}, err
	}
	if result.Error != "" {
		return leaderProductPageResult{}, fmt.Errorf("%s", result.Error)
	}
	return result, nil
}

func mapLeaderProduct(item leaderProductAPIItem) map[string]any {
	record := map[string]any{
		"uid":   item.SPU.ID,
		"title": item.SPU.Name,
	}
	if item.SPU.Icon != "" {
		record["imageUrl"] = item.SPU.Icon
	}
	if item.SPU.Price.SellingPrice > 0 {
		record["price"] = float64(item.SPU.Price.SellingPrice) / 100
	}
	if item.Shop.Name != "" {
		record["merchantName"] = item.Shop.Name
	}
	if item.Shop.AppID != "" {
		record["merchantId"] = item.Shop.AppID
	}
	if item.Shop.Icon != "" {
		record["merchantLogo"] = item.Shop.Icon
	}
	if item.HeadSupplier.Name != "" {
		record["headSupplierName"] = item.HeadSupplier.Name
	}
	if item.HeadSupplier.AppID != "" {
		record["headSupplierId"] = item.HeadSupplier.AppID
	}
	if item.SPU.HeadSupplierItemLink != "" {
		record["headSupplierItemLink"] = item.SPU.HeadSupplierItemLink
	}

	record["salesVolume"] = item.SPU.Sales.CumulativeSales
	record["monthlySales"] = fmt.Sprintf("%d", item.SPU.Sales.MonthlySales)
	record["salesText"] = fmt.Sprintf("已售卖 %d", item.SPU.Sales.CumulativeSales)
	record["promotionTime"] = leaderProductPromotionTime(item.Promote.StartTime, item.Promote.EndTime)
	record["finderCount"] = item.Promote.FinderCount
	record["isBrandGoodProduct"] = item.SPU.IsBrandGoodProduct
	record["isHotBrandProduct"] = item.SPU.IsHotBrandProduct

	commission := item.Promote.Commission
	commissionType := ""
	commissionMode := ""
	switch commission.CommissionType {
	case 1:
		commissionType = "2"
		commissionMode = "机构自行分配佣金"
	case 0:
		commissionType = "1"
		commissionMode = "达人选品公开佣金率"
	}
	rate := commission.CommissionRate
	if commission.CommissionType == 1 && commission.NormalCommissionRatio > 0 {
		rate = commission.NormalCommissionRatio
	}
	record["commissionRate"] = percentFromPPM(rate)
	record["publicCommissionRate"] = percentFromPPM(commission.NormalCommissionRatio)
	record["commissionAmount"] = float64(commission.Commission) / 100
	if commissionType != "" {
		record["commissionType"] = commissionType
	}
	if commissionMode != "" {
		record["commissionMode"] = commissionMode
		record["commissionTag"] = commissionMode
	}
	record["serviceFeeRate"] = percentFromPPM(item.Promote.ServiceFee.ServiceFeeRate)
	record["estimatedServiceFee"] = float64(item.Promote.ServiceFee.ServiceFee) / 100

	tags := make([]string, 0, len(item.Shop.ServiceGuarantees))
	for _, guarantee := range item.Shop.ServiceGuarantees {
		if strings.TrimSpace(guarantee.Desc) != "" {
			tags = append(tags, guarantee.Desc)
		}
	}
	if len(tags) > 0 {
		record["tags"] = tags
	}
	return record
}

func leaderProductPromotionTime(start, end string) string {
	if end == "4294967290" {
		return "永久"
	}
	if start != "" && end != "" {
		return start + " - " + end
	}
	if start != "" {
		return start
	}
	return end
}

func percentFromPPM(value int64) string {
	text := fmt.Sprintf("%.2f", float64(value)/10000)
	text = strings.TrimRight(strings.TrimRight(text, "0"), ".")
	return text + "%"
}
