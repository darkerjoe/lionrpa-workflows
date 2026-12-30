// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/store/login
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

const storeLoginInputSchema = `{
  "type": "object",
  "properties": {
    "account_id": {"type": "string", "minLength": 1}
  },
  "required": ["account_id"],
  "additionalProperties": false
}`

// LoginWorkflow checks the merchant login state, requests QR login when needed,
// and returns the business accounts after the WeChat client-side selection.
type LoginWorkflow struct {
	options AccountsOptions
}

// NewLogin builds the store login workflow with defaults.
func NewLogin() *LoginWorkflow {
	return &LoginWorkflow{options: DefaultAccountsOptions()}
}

// NewLoginWithOptions builds the store login workflow from options.
func NewLoginWithOptions(options AccountsOptions) (*LoginWorkflow, error) {
	if err := options.Validate(); err != nil {
		return nil, err
	}
	return &LoginWorkflow{options: options}, nil
}

// Name returns the workflow name.
func (w *LoginWorkflow) Name() string { return "wechat.store.login" }

// Version returns the workflow version.
func (w *LoginWorkflow) Version() string { return "0.1.0" }

// Description explains the workflow.
func (w *LoginWorkflow) Description() string {
	return "检查/完成微信小店登录，并在登录后返回业务号列表（扫码后的业务号选择在微信客户端）"
}

// Maturity marks this workflow as experimental.
func (w *LoginWorkflow) Maturity() rpaflow.Maturity { return rpaflow.MaturityExperimental }

// Risk declares workflow risk and capabilities.
func (w *LoginWorkflow) Risk() rpaflow.Risk {
	return rpaflow.Risk{
		Level:        rpaflow.RiskMedium,
		Capabilities: []string{"web", "login", "human", "store-account"},
		Description:  "登录失效时会请求人工扫码；扫码后仍需人在微信客户端选择业务号",
	}
}

// InputSchema returns the JSON Schema for workflow input.
func (w *LoginWorkflow) InputSchema() json.RawMessage { return json.RawMessage(storeLoginInputSchema) }

// Run ensures the profile is logged in and returns the account list.
func (w *LoginWorkflow) Run(ctx context.Context, env rpaflow.Environment, raw json.RawMessage) (rpaflow.Result, error) {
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
	envelope := newEnvelope("store_login", input.AccountID, w.options.HomeURL, []string{w.options.HomeURL}, 1, records)
	envelope.WorkflowVersion = w.Version()
	data, err := json.Marshal(envelope)
	if err != nil {
		return failed(fmt.Errorf("encode output: %w", err))
	}
	return rpaflow.Result{Status: rpaflow.StatusSucceeded, Output: data}, nil
}
