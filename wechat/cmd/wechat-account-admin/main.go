// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/cmd/wechat-account-admin
// +----------------------------------------------------------------------
// Command wechat-account-admin creates, lists and logs in WeChat accounts.
package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"sort"
	"syscall"
	"time"

	"github.com/darkerjoe/liongo-modules/browser"
	"github.com/darkerjoe/lionrpa-workflows/wechat/config"
	"github.com/darkerjoe/lionrpa-workflows/wechat/videos/login"
	"github.com/darkerjoe/lionrpa/account"
	"github.com/darkerjoe/lionrpa/channel"
	coreconfig "github.com/darkerjoe/lionrpa/config"
	"github.com/darkerjoe/lionrpa/engine"
	"github.com/darkerjoe/lionrpa/human"
	"github.com/darkerjoe/lionrpa/web"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

const (
	defaultPlatform = "wechat"
	defaultProduct  = "videos"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "create":
		err = runCreate(os.Args[2:])
	case "list":
		err = runList(os.Args[2:])
	case "login":
		err = runLogin(os.Args[2:])
	case "select-store":
		err = runSelectStore(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		logger.Error("wechat account admin failed", "error", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: wechat-account-admin <create|list|login|select-store> [flags]")
	fmt.Fprintln(os.Stderr, "  create       -rpa-config rpa.json -consumer dayushijie -label 主号")
	fmt.Fprintln(os.Stderr, "  list         -rpa-config rpa.json")
	fmt.Fprintln(os.Stderr, "  login        -rpa-config rpa.json -wechat-config wechat.json -account acc-...")
	fmt.Fprintln(os.Stderr, "  select-store -rpa-config rpa.json -wechat-config wechat.json -account acc-... -external-account-id wx...")
}

func runCreate(args []string) error {
	fs := flag.NewFlagSet("create", flag.ContinueOnError)
	rpaConfigPath := fs.String("rpa-config", "", "path to RPA runtime JSON config")
	consumer := fs.String("consumer", "", "consumer/project ID, e.g. dayushijie")
	label := fs.String("label", "", "account display label")
	platform := fs.String("platform", defaultPlatform, "platform")
	product := fs.String("product", defaultProduct, "product")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *rpaConfigPath == "" || *consumer == "" {
		return errors.New("-rpa-config and -consumer are required")
	}
	rpaCfg, err := coreconfig.LoadFile(*rpaConfigPath)
	if err != nil {
		return err
	}
	store, err := account.NewFileStore(rpaCfg.Account.StoreRoot)
	if err != nil {
		return fmt.Errorf("open account store: %w", err)
	}
	defer func() { _ = store.Close() }()
	ctx := context.Background()
	created, err := store.Create(ctx, account.CreateInput{
		ConsumerID: *consumer,
		Platform:   *platform,
		Product:    *product,
		Label:      *label,
	})
	if err != nil {
		return err
	}
	fmt.Printf("account created: %s\n", created.ID)
	fmt.Printf("profile_ref: %s\n", created.ProfileRef)
	fmt.Printf("status: %s\n", created.Status)
	return nil
}

func runList(args []string) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	rpaConfigPath := fs.String("rpa-config", "", "path to RPA runtime JSON config")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *rpaConfigPath == "" {
		return errors.New("-rpa-config is required")
	}
	rpaCfg, err := coreconfig.LoadFile(*rpaConfigPath)
	if err != nil {
		return err
	}
	store, err := account.NewFileStore(rpaCfg.Account.StoreRoot)
	if err != nil {
		return fmt.Errorf("open account store: %w", err)
	}
	defer func() { _ = store.Close() }()
	accounts, err := store.List(context.Background())
	if err != nil {
		return err
	}
	sort.Slice(accounts, func(i, j int) bool { return accounts[i].CreatedAt.Before(accounts[j].CreatedAt) })
	if len(accounts) == 0 {
		fmt.Println("no accounts")
		return nil
	}
	fmt.Printf("%-40s %-14s %-25s %s\n", "ID", "CONSUMER", "STATUS", "LABEL")
	for _, item := range accounts {
		fmt.Printf("%-40s %-14s %-25s %s\n", item.ID, item.ConsumerID, item.Status, item.Label)
	}
	return nil
}

func runLogin(args []string) error {
	fs := flag.NewFlagSet("login", flag.ContinueOnError)
	rpaConfigPath := fs.String("rpa-config", "", "path to RPA runtime JSON config")
	wechatConfigPath := fs.String("wechat-config", "", "path to WeChat workflow JSON config")
	accountID := fs.String("account", "", "RPA account ID")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *rpaConfigPath == "" || *wechatConfigPath == "" || *accountID == "" {
		return errors.New("-rpa-config, -wechat-config and -account are required")
	}
	rpaCfg, err := coreconfig.LoadFile(*rpaConfigPath)
	if err != nil {
		return err
	}
	wfCfg, err := config.LoadFile(*wechatConfigPath)
	if err != nil {
		return err
	}

	store, err := account.NewFileStore(rpaCfg.Account.StoreRoot)
	if err != nil {
		return fmt.Errorf("open account store: %w", err)
	}
	defer func() { _ = store.Close() }()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	acct, err := store.Get(ctx, *accountID)
	if err != nil {
		return err
	}
	if acct.Status == account.StatusDisabled {
		return fmt.Errorf("account %s is disabled", acct.ID)
	}

	manager, err := browser.NewManager(browser.ManagerOptions{
		ExecutablePath:      rpaCfg.Browser.ExecutablePath,
		AutoDownloadBrowser: rpaCfg.Browser.AutoDownloadBrowser,
		UserDataRoot:        rpaCfg.Browser.UserDataRoot,
		Headless:            rpaCfg.Browser.Headless,
		NoSandbox:           rpaCfg.Browser.NoSandbox,
		MaxWorkers:          rpaCfg.Browser.MaxWorkers,
		IdleTimeout:         rpaCfg.Browser.IdleTimeout.Std(),
		HealthCheckInterval: rpaCfg.Browser.HealthCheckInterval.Std(),
		PagePoolSize:        rpaCfg.Browser.PagePoolSize,
	})
	if err != nil {
		return fmt.Errorf("create browser manager: %w", err)
	}
	defer func() { _ = manager.Close() }()
	locker, err := account.NewFileLocker(rpaCfg.Account.StoreRoot, account.FileLockerOptions{
		Lease:     rpaCfg.Account.LockLease.Std(),
		Heartbeat: rpaCfg.Account.LockHeartbeat.Std(),
	})
	if err != nil {
		return fmt.Errorf("create account locker: %w", err)
	}

	accountManager, err := web.LoadAccounts(ctx, store, manager)
	if err != nil {
		return err
	}
	webChannel, err := web.New(manager, web.Options{Accounts: accountManager, AccountLocker: locker})
	if err != nil {
		return err
	}
	var loginWorkflow rpaflow.Workflow
	if acct.Product == "store-shop" {
		storeLogin, storeLoginErr := wfCfg.StoreLoginWorkflow()
		if storeLoginErr != nil {
			return storeLoginErr
		}
		loginWorkflow = storeLogin
	} else {
		videoLogin, videoLoginErr := login.NewWithOptions(wfCfg.LoginOptions())
		if videoLoginErr != nil {
			return videoLoginErr
		}
		loginWorkflow = videoLogin
	}
	handler := newQRHandler()
	defer handler.Cleanup()
	eng, err := engine.New(engine.Options{
		Channels:  []channel.Channel{webChannel},
		Workflows: []rpaflow.Workflow{loginWorkflow},
		Human:     handler,
	})
	if err != nil {
		return err
	}
	input, err := json.Marshal(map[string]string{"account_id": acct.ID})
	if err != nil {
		return err
	}
	result, err := eng.Run(ctx, loginWorkflow.Name(), input)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	acct.LastCheckAt = &now
	switch result.Status {
	case rpaflow.StatusSucceeded:
		acct.Status = account.StatusActive
		acct.LastLoginAt = &now
		acct.LastVerifiedAt = &now
		acct.NextCheckAt = nil
		acct.ReauthRequiredAt = nil
		acct.CheckFailures = 0
		acct.FailureReason = ""
		if acct.Product == "store-shop" {
			if current := currentStoreAccountID(result.Output); current != "" {
				acct.ExternalAccountID = current
			}
		}
		if _, err := store.Update(ctx, acct); err != nil {
			return err
		}
		fmt.Printf("account logged in: %s\n", acct.ID)
		return nil
	case rpaflow.StatusNeedsHuman:
		acct.FailureReason = "login_required"
		if acct.Status != account.StatusPendingLogin {
			acct.Status = account.StatusReauthRequired
			acct.ReauthRequiredAt = &now
		}
		_, _ = store.Update(ctx, acct)
		return errors.New("login was not completed")
	default:
		acct.FailureReason = "login_failed"
		_, _ = store.Update(ctx, acct)
		return fmt.Errorf("login check ended with status %q", result.Status)
	}
}

func runSelectStore(args []string) error {
	fs := flag.NewFlagSet("select-store", flag.ContinueOnError)
	rpaConfigPath := fs.String("rpa-config", "", "path to RPA runtime JSON config")
	wechatConfigPath := fs.String("wechat-config", "", "path to WeChat workflow JSON config")
	accountID := fs.String("account", "", "RPA account ID")
	externalAccountID := fs.String("external-account-id", "", "target business account ID (微信小店ID)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *rpaConfigPath == "" || *wechatConfigPath == "" || *accountID == "" || *externalAccountID == "" {
		return errors.New("-rpa-config, -wechat-config, -account and -external-account-id are required")
	}
	rpaCfg, err := coreconfig.LoadFile(*rpaConfigPath)
	if err != nil {
		return err
	}
	wfCfg, err := config.LoadFile(*wechatConfigPath)
	if err != nil {
		return err
	}
	store, err := account.NewFileStore(rpaCfg.Account.StoreRoot)
	if err != nil {
		return fmt.Errorf("open account store: %w", err)
	}
	defer func() { _ = store.Close() }()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	acct, err := store.Get(ctx, *accountID)
	if err != nil {
		return err
	}
	if acct.Status == account.StatusDisabled {
		return fmt.Errorf("account %s is disabled", acct.ID)
	}

	manager, err := browser.NewManager(browser.ManagerOptions{
		ExecutablePath:      rpaCfg.Browser.ExecutablePath,
		AutoDownloadBrowser: rpaCfg.Browser.AutoDownloadBrowser,
		UserDataRoot:        rpaCfg.Browser.UserDataRoot,
		Headless:            rpaCfg.Browser.Headless,
		NoSandbox:           rpaCfg.Browser.NoSandbox,
		MaxWorkers:          rpaCfg.Browser.MaxWorkers,
		IdleTimeout:         rpaCfg.Browser.IdleTimeout.Std(),
		HealthCheckInterval: rpaCfg.Browser.HealthCheckInterval.Std(),
		PagePoolSize:        rpaCfg.Browser.PagePoolSize,
	})
	if err != nil {
		return fmt.Errorf("create browser manager: %w", err)
	}
	defer func() { _ = manager.Close() }()
	locker, err := account.NewFileLocker(rpaCfg.Account.StoreRoot, account.FileLockerOptions{
		Lease:     rpaCfg.Account.LockLease.Std(),
		Heartbeat: rpaCfg.Account.LockHeartbeat.Std(),
	})
	if err != nil {
		return fmt.Errorf("create account locker: %w", err)
	}
	accountManager, err := web.LoadAccounts(ctx, store, manager)
	if err != nil {
		return err
	}
	webChannel, err := web.New(manager, web.Options{Accounts: accountManager, AccountLocker: locker})
	if err != nil {
		return err
	}
	selectWorkflow, err := wfCfg.SelectAccountWorkflow()
	if err != nil {
		return err
	}
	eng, err := engine.New(engine.Options{
		Channels:  []channel.Channel{webChannel},
		Workflows: []rpaflow.Workflow{selectWorkflow},
	})
	if err != nil {
		return err
	}
	input, err := json.Marshal(map[string]string{
		"account_id":          acct.ID,
		"external_account_id": *externalAccountID,
	})
	if err != nil {
		return err
	}
	result, err := eng.Run(ctx, selectWorkflow.Name(), input)
	if err != nil {
		return err
	}
	switch result.Status {
	case rpaflow.StatusSucceeded:
		now := time.Now().UTC()
		acct.ExternalAccountID = *externalAccountID
		acct.LastUsedAt = &now
		if _, err := store.Update(ctx, acct); err != nil {
			return err
		}
		fmt.Printf("business account selected: %s\n", *externalAccountID)
		fmt.Printf("account updated: %s\n", acct.ID)
		return nil
	case rpaflow.StatusNeedsHuman:
		return errors.New("login state is not valid; complete QR login first")
	default:
		return fmt.Errorf("business account selection ended with status %q", result.Status)
	}
}

func currentStoreAccountID(raw json.RawMessage) string {
	var output struct {
		Records []struct {
			UID     string `json:"uid"`
			Current bool   `json:"current"`
		} `json:"records"`
	}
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

type qrHandler struct {
	files []string
}

func newQRHandler() *qrHandler {
	return &qrHandler{}
}

func (h *qrHandler) Cleanup() {
	for _, path := range h.files {
		_ = os.Remove(path)
	}
	h.files = nil
}

func (h *qrHandler) Request(ctx context.Context, req human.Request) (human.Response, error) {
	if err := ctx.Err(); err != nil {
		return human.Response{}, err
	}
	var data struct {
		URL         string `json:"url"`
		ImageBase64 string `json:"image_base64"`
		MediaType   string `json:"media_type"`
	}
	if err := json.Unmarshal(req.Data, &data); err != nil {
		return human.Response{}, fmt.Errorf("decode login request: %w", err)
	}
	if data.ImageBase64 != "" {
		image, err := base64.StdEncoding.DecodeString(data.ImageBase64)
		if err != nil {
			return human.Response{}, fmt.Errorf("decode login QR: %w", err)
		}
		file, err := os.CreateTemp("", "lionrpa-login-*.png")
		if err != nil {
			return human.Response{}, fmt.Errorf("create login QR file: %w", err)
		}
		if _, err := file.Write(image); err != nil {
			_ = file.Close()
			return human.Response{}, fmt.Errorf("write login QR file: %w", err)
		}
		if err := file.Close(); err != nil {
			return human.Response{}, fmt.Errorf("close login QR file: %w", err)
		}
		h.files = append(h.files, file.Name())
		fmt.Printf("scan QR in the browser window or open: %s\n", file.Name())
	} else if data.URL != "" {
		fmt.Printf("open login page: %s\n", data.URL)
	}
	fmt.Println(req.Prompt)
	return human.Response{}, nil
}
