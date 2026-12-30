// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/accountapi/business_accounts
// +----------------------------------------------------------------------
package accountapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/darkerjoe/liongo-modules/browser"
	"github.com/darkerjoe/lionrpa/account"
	"github.com/darkerjoe/lionrpa/channel"
	"github.com/darkerjoe/lionrpa/engine"
	"github.com/darkerjoe/lionrpa/web"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

const storeShopProduct = "store-shop"

type businessAccountView struct {
	UID         string `json:"uid"`
	Title       string `json:"title"`
	Logo        string `json:"logo,omitempty"`
	Current     bool   `json:"current"`
	ShopType    int    `json:"shop_type,omitempty"`
	AccountType int    `json:"account_type,omitempty"`
}

type businessAccountWorkflowOutput struct {
	CapturedAt      time.Time             `json:"captured_at"`
	WorkflowVersion string                `json:"workflow_version"`
	Records         []businessAccountView `json:"records"`
}

func currentBusinessAccountID(raw json.RawMessage) string {
	var output businessAccountWorkflowOutput
	if err := json.Unmarshal(raw, &output); err != nil {
		return ""
	}
	for _, item := range output.Records {
		if item.Current {
			return item.UID
		}
	}
	return ""
}

func (s *Server) handleListBusinessAccounts(w http.ResponseWriter, r *http.Request) {
	item, ok := s.lookupStoreAccount(w, r)
	if !ok {
		return
	}
	workflow, err := s.wechat.AccountsWorkflow()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	result, err := s.runStoreWorkflow(r.Context(), workflow, map[string]string{"account_id": item.ID})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	output, ok := s.decodeBusinessAccountsResult(w, result)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"account_id":       item.ID,
		"captured_at":      output.CapturedAt,
		"workflow_version": output.WorkflowVersion,
		"accounts":         output.Records,
	})
}

func (s *Server) handleSelectBusinessAccount(w http.ResponseWriter, r *http.Request) {
	item, ok := s.lookupStoreAccount(w, r)
	if !ok {
		return
	}
	var body struct {
		ExternalAccountID string `json:"external_account_id"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	body.ExternalAccountID = strings.TrimSpace(body.ExternalAccountID)
	if body.ExternalAccountID == "" {
		writeError(w, http.StatusBadRequest, "external_account_id is required")
		return
	}
	workflow, err := s.wechat.SelectAccountWorkflow()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	result, err := s.runStoreWorkflow(r.Context(), workflow, map[string]string{
		"account_id":          item.ID,
		"external_account_id": body.ExternalAccountID,
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	output, ok := s.decodeBusinessAccountsResult(w, result)
	if !ok {
		return
	}
	now := time.Now().UTC()
	item.ExternalAccountID = body.ExternalAccountID
	item.LastUsedAt = &now
	updated, err := s.store.Update(r.Context(), item)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	response := map[string]any{
		"account":          toAccountView(updated),
		"selected":         nil,
		"captured_at":      output.CapturedAt,
		"workflow_version": output.WorkflowVersion,
	}
	if len(output.Records) > 0 {
		response["selected"] = output.Records[0]
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) lookupStoreAccount(w http.ResponseWriter, r *http.Request) (account.Account, bool) {
	item, ok := s.lookupAccount(w, r)
	if !ok {
		return account.Account{}, false
	}
	if item.Status == account.StatusDisabled {
		writeError(w, http.StatusConflict, "account is disabled")
		return account.Account{}, false
	}
	if item.Product != storeShopProduct {
		writeError(w, http.StatusConflict, "account product is not store-shop")
		return account.Account{}, false
	}
	return item, true
}

func (s *Server) runStoreWorkflow(ctx context.Context, workflow rpaflow.Workflow, input map[string]string) (rpaflow.Result, error) {
	manager, err := browser.NewManager(browser.ManagerOptions{
		ExecutablePath:      s.runtime.Browser.ExecutablePath,
		AutoDownloadBrowser: s.runtime.Browser.AutoDownloadBrowser,
		UserDataRoot:        s.runtime.Browser.UserDataRoot,
		Headless:            s.runtime.Browser.Headless,
		NoSandbox:           s.runtime.Browser.NoSandbox,
		MaxWorkers:          s.runtime.Browser.MaxWorkers,
		IdleTimeout:         s.runtime.Browser.IdleTimeout.Std(),
		HealthCheckInterval: s.runtime.Browser.HealthCheckInterval.Std(),
		PagePoolSize:        s.runtime.Browser.PagePoolSize,
	})
	if err != nil {
		return rpaflow.Result{}, fmt.Errorf("create browser manager: %w", err)
	}
	defer func() { _ = manager.Close() }()
	accountManager, err := web.LoadAccounts(ctx, s.store, manager)
	if err != nil {
		return rpaflow.Result{}, err
	}
	webChannel, err := web.New(manager, web.Options{Accounts: accountManager, AccountLocker: s.locker})
	if err != nil {
		return rpaflow.Result{}, err
	}
	eng, err := engine.New(engine.Options{
		Channels:  []channel.Channel{webChannel},
		Workflows: []rpaflow.Workflow{workflow},
	})
	if err != nil {
		return rpaflow.Result{}, err
	}
	raw, err := json.Marshal(input)
	if err != nil {
		return rpaflow.Result{}, err
	}
	return eng.Run(ctx, workflow.Name(), raw)
}

func (s *Server) decodeBusinessAccountsResult(w http.ResponseWriter, result rpaflow.Result) (businessAccountWorkflowOutput, bool) {
	var output businessAccountWorkflowOutput
	switch result.Status {
	case rpaflow.StatusSucceeded:
		if err := json.Unmarshal(result.Output, &output); err != nil {
			writeError(w, http.StatusInternalServerError, "decode store workflow output: "+err.Error())
			return businessAccountWorkflowOutput{}, false
		}
		return output, true
	case rpaflow.StatusNeedsHuman:
		writeError(w, http.StatusConflict, "store login is not valid; complete QR login first")
		return businessAccountWorkflowOutput{}, false
	default:
		err := errors.New("store workflow did not succeed")
		if len(result.Output) > 0 {
			err = fmt.Errorf("store workflow status %q", result.Status)
		}
		writeError(w, http.StatusBadGateway, err.Error())
		return businessAccountWorkflowOutput{}, false
	}
}
