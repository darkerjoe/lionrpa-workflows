// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/store/leaders
// +----------------------------------------------------------------------
package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/darkerjoe/lionrpa-workflows/wechat/internal/platform"
	"github.com/darkerjoe/lionrpa/channel"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

const leadersInputSchema = `{
  "type": "object",
  "properties": {
    "account_id": {"type": "string", "minLength": 1}
  },
  "required": ["account_id"],
  "additionalProperties": false
}`

// LeadersWorkflow reads the logged-in leader's data-center metrics.
type LeadersWorkflow struct {
	options LeadersOptions
}

// NewLeaders builds the leader data workflow with defaults.
func NewLeaders() *LeadersWorkflow {
	return &LeadersWorkflow{options: DefaultLeadersOptions()}
}

// NewLeadersWithOptions builds the leader data workflow from explicit options.
func NewLeadersWithOptions(options LeadersOptions) (*LeadersWorkflow, error) {
	if err := options.Validate(); err != nil {
		return nil, err
	}
	return &LeadersWorkflow{options: options}, nil
}

// Validate rejects incomplete leader workflow options.
func (o LeadersOptions) Validate() error {
	if err := o.Common.Validate(); err != nil {
		return err
	}
	if o.LoginURL == "" || o.DataURL == "" || o.PeriodTabLabel == "" || o.LoginCookie == "" {
		return errInvalidOptions("leader options are incomplete")
	}
	return nil
}

// Name returns the workflow name.
func (w *LeadersWorkflow) Name() string { return "wechat.leaders.crawl" }

// Version returns the workflow version.
func (w *LeadersWorkflow) Version() string { return "0.1.2" }

// Description explains the workflow.
func (w *LeadersWorkflow) Description() string {
	return "读取团长后台数据中心的近30天核心经营指标（只读）"
}

// Maturity marks this workflow as experimental pending real-page validation.
func (w *LeadersWorkflow) Maturity() rpaflow.Maturity { return rpaflow.MaturityExperimental }

// Risk declares workflow risk and capabilities.
func (w *LeadersWorkflow) Risk() rpaflow.Risk {
	return rpaflow.Risk{
		Level:        rpaflow.RiskLow,
		Capabilities: []string{"web", "store-data"},
		Description:  "只读取团长数据中心近30天指标，不修改后台数据",
	}
}

// InputSchema returns the JSON Schema for workflow input.
func (w *LeadersWorkflow) InputSchema() json.RawMessage { return json.RawMessage(leadersInputSchema) }

type leadersInput struct {
	AccountID string `json:"account_id"`
}

// Run reads and returns the leader data center's 30-day metrics.
func (w *LeadersWorkflow) Run(ctx context.Context, env rpaflow.Environment, raw json.RawMessage) (rpaflow.Result, error) {
	var input leadersInput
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

	pending, err := ensureLogin(ctx, env, page, w.options.DataURL, w.options.LoginURL, w.options.Common, w.options.LoginCookie)
	if err != nil {
		return failed(fmt.Errorf("verify store login: %w", err))
	}
	if pending != nil {
		return rpaflow.Result{Status: rpaflow.StatusNeedsHuman, Human: pending}, nil
	}
	defer persistStoreCookies(page, w.options.Common)
	if err := page.Navigate(ctx, w.options.DataURL); err != nil {
		return failed(fmt.Errorf("open data center: %w", err))
	}
	if _, err := waitForShadowText(ctx, page, w.options.Common.ShadowHost, "动销GMV", w.options.Common); err != nil {
		return failed(fmt.Errorf("data center did not load: %w", err))
	}
	if err := selectShadowTab(ctx, page, w.options.Common.ShadowHost, w.options.PeriodTabLabel, w.options.Common); err != nil {
		return failed(err)
	}
	if w.options.Common.PollInterval > 0 {
		time.Sleep(2 * w.options.Common.PollInterval)
	}
	text, err := shadowBodyText(ctx, page, w.options.Common.ShadowHost)
	if err != nil {
		return failed(fmt.Errorf("read data center text: %w", err))
	}

	record := parseLeaderMetrics(text)
	if len(record) == 0 {
		return failed(errors.New("store: leader metrics were not found"))
	}
	if title := pageTitle(ctx, page); title != "" {
		record["title"] = title
	}
	if identity, identityErr := readAgencyIdentity(ctx, page); identityErr == nil {
		if identity.UID != "" {
			record["uid"] = identity.UID
		}
		if identity.Title != "" {
			record["title"] = identity.Title
		}
	}
	periodStart, periodEnd := parsePeriodRange(text)
	envelope := newEnvelope("leaders", input.AccountID, w.options.DataURL, nil, 1, []map[string]any{record})
	envelope.WorkflowVersion = w.Version()
	envelope.Period = w.options.PeriodTabLabel
	envelope.PeriodStart = periodStart
	envelope.PeriodEnd = periodEnd
	data, err := json.Marshal(envelope)
	if err != nil {
		return failed(fmt.Errorf("encode output: %w", err))
	}
	return rpaflow.Result{Status: rpaflow.StatusSucceeded, Output: data}, nil
}

// failed returns a failed workflow result.
func failed(err error) (rpaflow.Result, error) {
	return rpaflow.Result{Status: rpaflow.StatusFailed}, err
}
