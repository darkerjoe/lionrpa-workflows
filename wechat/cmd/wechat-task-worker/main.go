// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/cmd/wechat-task-worker
// +----------------------------------------------------------------------
// Command wechat-task-worker runs queued WeChat workflow tasks.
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
	creatorscrawl "github.com/darkerjoe/lionrpa-workflows/wechat/creators/crawl"
	"github.com/darkerjoe/lionrpa-workflows/wechat/videos/crawl"
	"github.com/darkerjoe/lionrpa-workflows/wechat/videos/login"
	"github.com/darkerjoe/lionrpa-workflows/wechat/videos/publish"
	"github.com/darkerjoe/lionrpa/account"
	"github.com/darkerjoe/lionrpa/channel"
	coreconfig "github.com/darkerjoe/lionrpa/config"
	coredataset "github.com/darkerjoe/lionrpa/dataset"
	"github.com/darkerjoe/lionrpa/engine"
	"github.com/darkerjoe/lionrpa/notify"
	"github.com/darkerjoe/lionrpa/task"
	taskworker "github.com/darkerjoe/lionrpa/task/worker"
	"github.com/darkerjoe/lionrpa/web"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

func main() {
	rpaConfigPath := flag.String("rpa-config", "", "path to RPA runtime JSON config")
	wechatConfigPath := flag.String("wechat-config", "", "path to WeChat workflow JSON config")
	once := flag.Bool("once", false, "claim and run at most one task, then exit")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)
	if err := run(*rpaConfigPath, *wechatConfigPath, *once, logger); err != nil {
		logger.Error("wechat task worker failed", "error", err)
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
	if rpaCfg.Tasks.StoreRoot == "" {
		return errors.New("rpa config tasks.store_root is required")
	}
	if rpaCfg.Worker.ID == "" {
		return errors.New("rpa config worker.id is required")
	}

	accountStore, err := account.NewFileStore(rpaCfg.Account.StoreRoot)
	if err != nil {
		return fmt.Errorf("open account store: %w", err)
	}
	defer func() { _ = accountStore.Close() }()
	queue, err := task.NewFileStore(rpaCfg.Tasks.StoreRoot)
	if err != nil {
		return fmt.Errorf("open task store: %w", err)
	}
	defer func() { _ = queue.Close() }()
	var datasetStore *coredataset.FileStore
	if rpaCfg.Datasets.StoreRoot != "" {
		datasetStore, err = coredataset.OpenFileStore(rpaCfg.Datasets.StoreRoot, nil)
		if err != nil {
			return fmt.Errorf("open dataset store: %w", err)
		}
	}
	notifier, err := notify.NewFromConfig(rpaCfg.Notifications, logger)
	if err != nil {
		return fmt.Errorf("configure notifications: %w", err)
	}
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
	accountManager, err := web.LoadAccounts(ctx, accountStore, manager)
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
	creatorCrawlWorkflow := creatorscrawl.New(crawlWorkflow)
	loginWorkflow, err := login.NewWithOptions(wfCfg.LoginOptions())
	if err != nil {
		return err
	}
	leadersWorkflow, err := wfCfg.LeadersWorkflow()
	if err != nil {
		return err
	}
	leaderProductsWorkflow, err := wfCfg.LeaderProductsWorkflow()
	if err != nil {
		return err
	}
	merchantsWorkflow, err := wfCfg.MerchantsWorkflow()
	if err != nil {
		return err
	}
	accountsWorkflow, err := wfCfg.AccountsWorkflow()
	if err != nil {
		return err
	}
	selectAccountWorkflow, err := wfCfg.SelectAccountWorkflow()
	if err != nil {
		return err
	}
	storeLoginWorkflow, err := wfCfg.StoreLoginWorkflow()
	if err != nil {
		return err
	}
	eng, err := engine.New(engine.Options{
		Channels:  []channel.Channel{webChannel},
		Workflows: []rpaflow.Workflow{publishWorkflow, crawlWorkflow, creatorCrawlWorkflow, loginWorkflow, leadersWorkflow, leaderProductsWorkflow, merchantsWorkflow, accountsWorkflow, selectAccountWorkflow, storeLoginWorkflow},
	})
	if err != nil {
		return err
	}
	w, err := taskworker.New(taskworker.Options{
		Store:        queue,
		Engine:       eng,
		WorkerID:     rpaCfg.Worker.ID,
		Lease:        rpaCfg.Worker.Lease.Std(),
		PollInterval: rpaCfg.Worker.PollInterval.Std(),
		RetryBackoff: rpaCfg.Worker.RetryBackoff.Std(),
		OnResult: func(item task.Task) {
			logger.Info("task result",
				"task_id", item.ID,
				"workflow", item.Workflow,
				"status", item.Status,
				"attempts", item.Attempts,
				"max_attempts", item.MaxAttempts,
				"error", item.Error,
			)
			if datasetStore != nil && item.Status == task.StatusSucceeded && len(item.Output) > 0 {
				ingestCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				if err := datasetStore.IngestWorkflow(ingestCtx, item.Workflow, item.Input, item.Output); err != nil {
					logger.Error("dataset ingest failed", "task_id", item.ID, "workflow", item.Workflow, "error", err)
				}
				cancel()
			}
			if notifier != nil && (item.Status == task.StatusFailed || item.Status == task.StatusNeedsHuman) {
				if err := notifier.Notify(context.Background(), notify.TaskEvent(item)); err != nil {
					logger.Warn("task notification failed", "task_id", item.ID, "workflow", item.Workflow, "status", item.Status, "error", err)
				}
			}
		},
	})
	if err != nil {
		return err
	}

	if once {
		item, claimed, err := w.RunOnce(ctx)
		if err != nil {
			return err
		}
		if !claimed {
			logger.Info("task queue empty")
			return nil
		}
		logger.Info("task completed or deferred",
			"task_id", item.ID,
			"workflow", item.Workflow,
			"status", item.Status,
			"attempts", item.Attempts,
		)
		return nil
	}
	logger.Info("wechat task worker started",
		"worker_id", rpaCfg.Worker.ID,
		"tasks_root", rpaCfg.Tasks.StoreRoot,
		"lease", rpaCfg.Worker.Lease.Std().String(),
		"poll_interval", rpaCfg.Worker.PollInterval.Std().String(),
		"retry_backoff", rpaCfg.Worker.RetryBackoff.Std().String(),
	)
	if err := w.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}
