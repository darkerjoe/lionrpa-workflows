// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/store/accounts
// +----------------------------------------------------------------------
package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/darkerjoe/lionrpa-workflows/wechat/internal/platform"
	"github.com/darkerjoe/lionrpa/channel"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

const accountsInputSchema = `{
  "type": "object",
  "properties": {
    "account_id": {"type": "string", "minLength": 1}
  },
  "required": ["account_id"],
  "additionalProperties": false
}`

// AccountsWorkflow reads the business accounts available to the current
// shop login through the page's own shop-switcher list endpoint.
type AccountsWorkflow struct {
	options AccountsOptions
}

// NewAccounts builds the account-list workflow with defaults.
func NewAccounts() *AccountsWorkflow {
	return &AccountsWorkflow{options: DefaultAccountsOptions()}
}

// NewAccountsWithOptions builds the account-list workflow from options.
func NewAccountsWithOptions(options AccountsOptions) (*AccountsWorkflow, error) {
	if err := options.Validate(); err != nil {
		return nil, err
	}
	return &AccountsWorkflow{options: options}, nil
}

// Name returns the workflow name.
func (w *AccountsWorkflow) Name() string { return "wechat.store.accounts" }

// Version returns the workflow version.
func (w *AccountsWorkflow) Version() string { return "0.1.0" }

// Description explains the workflow.
func (w *AccountsWorkflow) Description() string {
	return "读取当前微信号可登录/可切换的微信小店业务号列表（只读）"
}

// Maturity marks this workflow as experimental pending auth-header validation.
func (w *AccountsWorkflow) Maturity() rpaflow.Maturity { return rpaflow.MaturityExperimental }

// Risk declares workflow risk and capabilities.
func (w *AccountsWorkflow) Risk() rpaflow.Risk {
	return rpaflow.Risk{
		Level:        rpaflow.RiskLow,
		Capabilities: []string{"web", "store-data"},
		Description:  "只读取业务号列表；不切换店铺、不改登录状态",
	}
}

// InputSchema returns the JSON Schema for workflow input.
func (w *AccountsWorkflow) InputSchema() json.RawMessage { return json.RawMessage(accountsInputSchema) }

type accountsInput struct {
	AccountID string `json:"account_id"`
}

type storeAccountListResponse struct {
	Current string `json:"current"`
	Error   string `json:"error"`
	Data    struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		List []struct {
			AppID       string `json:"appid"`
			Nickname    string `json:"nickname"`
			HeadImgURL  string `json:"headimgurl"`
			ShopType    int    `json:"shopType"`
			AccountType int    `json:"ecAcctType"`
		} `json:"list"`
	} `json:"data"`
}

type storeAccount struct {
	ID          string
	Title       string
	Logo        string
	Current     bool
	ShopType    int
	AccountType int
}

func fetchStoreAccounts(ctx context.Context, page *platform.Page, options AccountsOptions) (string, []storeAccount, error) {
	script := `(async () => {
		const cookieName = __COOKIE__;
		const headerName = __HEADER__;
		const path = __PATH__;
		const entry = (document.cookie || '').split('; ').find((item) => item.startsWith(cookieName + '='));
		const token = entry ? entry.slice(cookieName.length + 1) : '';
		if (!token) return {error: 'credential cookie not found'};
		const current = window.__INITIAL_PINIA_DATA__?.baseStore?.initialState?.userInfo?.appid || '';
		const response = await fetch(path, {
			credentials: 'include',
			headers: {[headerName]: token, Accept: 'application/json'}
		});
		if (!response.ok) return {error: 'HTTP ' + response.status};
		const data = await response.json();
		return {current: current, data: data};
	})()`
	script = strings.ReplaceAll(script, "__COOKIE__", fmt.Sprintf("%q", options.CredentialCookie))
	script = strings.ReplaceAll(script, "__HEADER__", fmt.Sprintf("%q", options.CredentialHeader))
	script = strings.ReplaceAll(script, "__PATH__", fmt.Sprintf("%q", options.SwitchListPath))
	result, err := decodeEval[storeAccountListResponse](ctx, page, script)
	if err != nil {
		return "", nil, err
	}
	if result.Error != "" {
		return "", nil, errors.New(result.Error)
	}
	if result.Data.Code != 0 {
		return "", nil, fmt.Errorf("code %d: %s", result.Data.Code, result.Data.Msg)
	}
	accounts := make([]storeAccount, 0, len(result.Data.List))
	for _, item := range result.Data.List {
		accounts = append(accounts, storeAccount{
			ID:          item.AppID,
			Title:       item.Nickname,
			Logo:        item.HeadImgURL,
			Current:     result.Current != "" && item.AppID == result.Current,
			ShopType:    item.ShopType,
			AccountType: item.AccountType,
		})
	}
	return result.Current, accounts, nil
}

// Run reads and returns the shop-switcher business-account list.
func (w *AccountsWorkflow) Run(ctx context.Context, env rpaflow.Environment, raw json.RawMessage) (rpaflow.Result, error) {
	var input accountsInput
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
	if err := page.Navigate(ctx, w.options.HomeURL); err != nil {
		return failed(fmt.Errorf("open store home: %w", err))
	}
	if _, err := waitForShadowText(ctx, page, w.options.Common.ShadowHost, "店铺体验分", w.options.Common); err != nil {
		return failed(fmt.Errorf("store home did not load: %w", err))
	}

	_, accounts, err := fetchStoreAccounts(ctx, page, w.options)
	if err != nil {
		return failed(fmt.Errorf("read shop switcher list: %w", err))
	}
	records := make([]map[string]any, 0, len(accounts))
	for _, item := range accounts {
		record := map[string]any{
			"uid":     item.ID,
			"title":   item.Title,
			"current": item.Current,
		}
		if item.Logo != "" {
			record["logo"] = item.Logo
		}
		if item.ShopType != 0 {
			record["shopType"] = item.ShopType
		}
		if item.AccountType != 0 {
			record["accountType"] = item.AccountType
		}
		records = append(records, record)
	}
	sourceURL := w.options.SwitchListPath
	if strings.HasPrefix(sourceURL, "/") {
		sourceURL = "https://store.weixin.qq.com" + sourceURL
	}
	envelope := newEnvelope("store_accounts", input.AccountID, sourceURL, []string{w.options.HomeURL}, 1, records)
	envelope.WorkflowVersion = w.Version()
	data, err := json.Marshal(envelope)
	if err != nil {
		return failed(fmt.Errorf("encode output: %w", err))
	}
	return rpaflow.Result{Status: rpaflow.StatusSucceeded, Output: data}, nil
}
