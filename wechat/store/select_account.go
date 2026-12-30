// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/store/select_account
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

const selectAccountInputSchema = `{
  "type": "object",
  "properties": {
    "account_id": {"type": "string", "minLength": 1},
    "external_account_id": {"type": "string", "minLength": 1}
  },
  "required": ["account_id", "external_account_id"],
  "additionalProperties": false
}`

// SelectAccountWorkflow switches the current persistent shop profile to one
// business account (微信小店ID) without requiring a new QR login.
type SelectAccountWorkflow struct {
	options AccountsOptions
}

// NewSelectAccount builds the selection workflow with defaults.
func NewSelectAccount() *SelectAccountWorkflow {
	return &SelectAccountWorkflow{options: DefaultAccountsOptions()}
}

// NewSelectAccountWithOptions builds the selection workflow from options.
func NewSelectAccountWithOptions(options AccountsOptions) (*SelectAccountWorkflow, error) {
	if err := options.Validate(); err != nil {
		return nil, err
	}
	return &SelectAccountWorkflow{options: options}, nil
}

// Name returns the workflow name.
func (w *SelectAccountWorkflow) Name() string { return "wechat.store.select_account" }

// Version returns the workflow version.
func (w *SelectAccountWorkflow) Version() string { return "0.1.0" }

// Description explains the workflow.
func (w *SelectAccountWorkflow) Description() string {
	return "在现有持久登录 Profile 中切换到指定微信小店业务号（无需重新扫码）"
}

// Maturity marks this workflow as experimental.
func (w *SelectAccountWorkflow) Maturity() rpaflow.Maturity { return rpaflow.MaturityExperimental }

// Risk declares workflow risk and capabilities.
func (w *SelectAccountWorkflow) Risk() rpaflow.Risk {
	return rpaflow.Risk{
		Level:        rpaflow.RiskMedium,
		Capabilities: []string{"web", "store-account"},
		Description:  "会切换当前登录 Profile 的业务号上下文，但不修改业务数据",
	}
}

// InputSchema returns the JSON Schema for workflow input.
func (w *SelectAccountWorkflow) InputSchema() json.RawMessage {
	return json.RawMessage(selectAccountInputSchema)
}

type selectAccountInput struct {
	AccountID         string `json:"account_id"`
	ExternalAccountID string `json:"external_account_id"`
}

// Run switches the profile to the requested business account.
func (w *SelectAccountWorkflow) Run(ctx context.Context, env rpaflow.Environment, raw json.RawMessage) (rpaflow.Result, error) {
	var input selectAccountInput
	if err := json.Unmarshal(raw, &input); err != nil {
		return failed(invalidInput("invalid input"))
	}
	input.AccountID = strings.TrimSpace(input.AccountID)
	input.ExternalAccountID = strings.TrimSpace(input.ExternalAccountID)
	if input.AccountID == "" || input.ExternalAccountID == "" {
		return failed(invalidInput("account_id and external_account_id are required"))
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

	current, accounts, err := fetchStoreAccounts(ctx, page, w.options)
	if err != nil {
		return failed(fmt.Errorf("read shop switcher list: %w", err))
	}
	target := findStoreAccount(accounts, input.ExternalAccountID)
	if target == nil {
		return failed(fmt.Errorf("store: business account %q is not available to this profile", input.ExternalAccountID))
	}
	if current != input.ExternalAccountID {
		if err := switchStore(ctx, page, target.Title, input.ExternalAccountID, w.options.Common); err != nil {
			return failed(err)
		}
	}

	record := map[string]any{
		"uid":     target.ID,
		"title":   target.Title,
		"current": true,
	}
	if target.Logo != "" {
		record["logo"] = target.Logo
	}
	envelope := newEnvelope("store_selection", input.AccountID, w.options.HomeURL, []string{w.options.HomeURL}, 1, []map[string]any{record})
	envelope.WorkflowVersion = w.Version()
	data, err := json.Marshal(envelope)
	if err != nil {
		return failed(fmt.Errorf("encode output: %w", err))
	}
	return rpaflow.Result{Status: rpaflow.StatusSucceeded, Output: data}, nil
}

func findStoreAccount(accounts []storeAccount, id string) *storeAccount {
	for i := range accounts {
		if accounts[i].ID == id {
			return &accounts[i]
		}
	}
	return nil
}

func switchStore(ctx context.Context, page *platform.Page, title, targetID string, common CommonOptions) error {
	script := `(async () => {
		const switchButton = [...document.querySelectorAll('*')]
			.find((el) => el.children.length === 0 && ((el.textContent || '').trim() === '切换店铺'));
		if (switchButton) {
			const opener = switchButton.closest('div.cursor-pointer, button, a') || switchButton;
			opener.click();
			await new Promise((resolve) => setTimeout(resolve, 300));
		}
		const item = [...document.querySelectorAll('*')]
			.find((el) => el.children.length === 0 && ((el.textContent || '').trim() === __TITLE__));
		if (!item) return 'item not found';
		const clickable = item.closest('div[class*="cursor-pointer"]') || item;
		clickable.click();
		return '';
	})()`
	script = strings.ReplaceAll(script, "__TITLE__", fmt.Sprintf("%q", title))
	result, err := page.Eval(ctx, script)
	if err != nil {
		return fmt.Errorf("store: open shop switcher: %w", err)
	}
	if message, _ := result.(string); message != "" {
		return errors.New("store: " + message)
	}
	err = waitFor(ctx, common.UITimeout, common.PollInterval, func() (bool, error) {
		current, err := currentStoreID(ctx, page)
		if err != nil {
			return false, nil
		}
		return current == targetID, nil
	})
	if err != nil {
		return fmt.Errorf("store: business account did not switch: %w", err)
	}
	return nil
}

func currentStoreID(ctx context.Context, page *platform.Page) (string, error) {
	raw, err := page.Eval(ctx, `window.__INITIAL_PINIA_DATA__?.baseStore?.initialState?.userInfo?.appid || ''`)
	if err != nil {
		return "", err
	}
	value, _ := raw.(string)
	return strings.TrimSpace(value), nil
}
