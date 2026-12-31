// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/cmd/wechat-account-keeper
// +----------------------------------------------------------------------
// Command wechat-account-keeper runs the WeChat account health keeper.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/darkerjoe/liongo-modules/browser"
	"github.com/darkerjoe/lionrpa-workflows/wechat/config"
	"github.com/darkerjoe/lionrpa-workflows/wechat/videos/crawl"
	"github.com/darkerjoe/lionrpa-workflows/wechat/videos/login"
	"github.com/darkerjoe/lionrpa-workflows/wechat/videos/publish"
	"github.com/darkerjoe/lionrpa/account"
	"github.com/darkerjoe/lionrpa/account/keeper"
	"github.com/darkerjoe/lionrpa/channel"
	coreconfig "github.com/darkerjoe/lionrpa/config"
	"github.com/darkerjoe/lionrpa/engine"
	"github.com/darkerjoe/lionrpa/notify"
	"github.com/darkerjoe/lionrpa/web"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

func main() {
	rpaConfigPath := flag.String("rpa-config", "", "path to RPA runtime JSON config")
	wechatConfigPath := flag.String("wechat-config", "", "path to WeChat workflow JSON config")
	once := flag.Bool("once", false, "run one keeper cycle and exit")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	if err := run(*rpaConfigPath, *wechatConfigPath, *once, logger); err != nil {
		logger.Error("wechat account keeper failed", "error", err)
		os.Exit(1)
	}
}

func run(rpaConfigPath, wechatConfigPath string, once bool, logger *slog.Logger) error {
	if rpaConfigPath == "" || wechatConfigPath == "" {
		return errors.New("both -rpa-config and -wechat-config are required")
	}
	rpaCfg, err := coreconfig.LoadFile(rpaConfigPath)
	if err != nil {
		return err
	}
	wfCfg, err := config.LoadFile(wechatConfigPath)
	if err != nil {
		return err
	}
	if rpaCfg.Keeper.Workflow == "" {
		return errors.New("rpa config keeper.workflow is required")
	}
	if rpaCfg.Keeper.Interval <= 0 {
		return errors.New("rpa config keeper.interval must be positive")
	}
	notifier, err := notify.NewFromConfig(rpaCfg.Notifications, logger)
	if err != nil {
		return fmt.Errorf("configure notifications: %w", err)
	}

	store, err := account.NewFileStore(rpaCfg.Account.StoreRoot)
	if err != nil {
		return fmt.Errorf("open account store: %w", err)
	}
	defer func() { _ = store.Close() }()
	locker, err := account.NewFileLocker(rpaCfg.Account.StoreRoot, account.FileLockerOptions{
		Lease:     rpaCfg.Account.LockLease.Std(),
		Heartbeat: rpaCfg.Account.LockHeartbeat.Std(),
	})
	if err != nil {
		return fmt.Errorf("create account locker: %w", err)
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

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	accountManager, err := web.LoadAccounts(ctx, store, manager)
	if err != nil {
		return err
	}
	webChannel, err := web.New(manager, web.Options{Accounts: accountManager, AccountLocker: locker})
	if err != nil {
		return err
	}
	publishWorkflow, err := publish.NewWithOptions(wfCfg.PublishOptions())
	if err != nil {
		return err
	}
	crawlWorkflow, err := crawl.NewWithOptions(wfCfg.CrawlOptions())
	if err != nil {
		return err
	}
	loginWorkflow, err := login.NewWithOptions(wfCfg.LoginOptions())
	if err != nil {
		return err
	}
	storeLoginWorkflow, err := wfCfg.StoreLoginWorkflow()
	if err != nil {
		return err
	}
	workflowNames := map[string]bool{
		publishWorkflow.Name():    true,
		crawlWorkflow.Name():      true,
		loginWorkflow.Name():      true,
		storeLoginWorkflow.Name(): true,
	}
	if !workflowNames[rpaCfg.Keeper.Workflow] {
		return fmt.Errorf("keeper workflow %q is not registered by this worker", rpaCfg.Keeper.Workflow)
	}

	eng, err := engine.New(engine.Options{
		Channels:  []channel.Channel{webChannel},
		Workflows: []rpaflow.Workflow{publishWorkflow, crawlWorkflow, loginWorkflow, storeLoginWorkflow},
	})
	if err != nil {
		return err
	}
	accountKeeper, err := keeper.New(keeper.Options{
		Store:    store,
		Engine:   eng,
		Workflow: rpaCfg.Keeper.Workflow,
		WorkflowFor: func(item account.Account) string {
			if item.Product == "store-shop" {
				return storeLoginWorkflow.Name()
			}
			return rpaCfg.Keeper.Workflow
		},
		Interval:   rpaCfg.Keeper.Interval.Std(),
		MaxJitter:  rpaCfg.Keeper.MaxJitter.Std(),
		MaxBackoff: rpaCfg.Keeper.MaxBackoff.Std(),
		AlertAfter: rpaCfg.Keeper.AlertAfter,
		OnResults: func(results []keeper.CheckResult) {
			logResults(logger, results)
		},
		OnAlert: func(alert keeper.Alert) {
			logger.Warn("account alert",
				"account_id", alert.AccountID,
				"kind", alert.Kind,
				"failures", alert.Failures,
				"message", alert.Message,
				"at", alert.At.UTC().Format(time.RFC3339),
			)
			if notifier != nil {
				event := notify.Event{
					Version: notify.Version, Event: "account.alert", At: alert.At,
					AccountID: alert.AccountID, Kind: alert.Kind,
					Failures: alert.Failures, Message: alert.Message,
				}
				if err := notifier.Notify(context.Background(), event); err != nil {
					logger.Warn("account alert notification failed", "account_id", alert.AccountID, "kind", alert.Kind, "error", err)
				}
			}
		},
	})
	if err != nil {
		return err
	}

	if once {
		results, err := accountKeeper.RunOnce(ctx)
		if err != nil {
			return err
		}
		logResults(logger, results)
		return nil
	}
	logger.Info("wechat account keeper started",
		"workflow", rpaCfg.Keeper.Workflow,
		"interval", rpaCfg.Keeper.Interval.Std().String(),
		"max_jitter", rpaCfg.Keeper.MaxJitter.Std().String(),
		"max_backoff", rpaCfg.Keeper.MaxBackoff.Std().String(),
		"alert_after", rpaCfg.Keeper.AlertAfter,
	)
	if err := accountKeeper.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}

func logResults(logger *slog.Logger, results []keeper.CheckResult) {
	for _, result := range results {
		attrs := []any{
			"account_id", result.AccountID,
			"status", result.Status,
			"verified", result.Verified,
			"requires_human", result.Human != nil,
		}
		if result.Err != nil {
			attrs = append(attrs, "error", result.Err)
		}
		logger.Info("account health check", attrs...)
	}
}
