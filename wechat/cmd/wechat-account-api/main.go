// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/cmd/wechat-account-api
// +----------------------------------------------------------------------
// Command wechat-account-api serves the WeChat account HTTP API.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/darkerjoe/lionrpa-workflows/wechat/accountapi"
	"github.com/darkerjoe/lionrpa-workflows/wechat/config"
	coreconfig "github.com/darkerjoe/lionrpa/config"
)

func main() {
	rpaConfigPath := flag.String("rpa-config", "", "path to RPA runtime JSON config")
	wechatConfigPath := flag.String("wechat-config", "", "path to WeChat workflow JSON config")
	flag.Parse()
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)
	if err := run(*rpaConfigPath, *wechatConfigPath, logger); err != nil {
		logger.Error("wechat account api failed", "error", err)
		os.Exit(1)
	}
}

func run(rpaConfigPath, wechatConfigPath string, logger *slog.Logger) error {
	if rpaConfigPath == "" || wechatConfigPath == "" {
		return errors.New("both -rpa-config and -wechat-config are required")
	}
	rpaCfg, err := coreconfig.LoadFile(rpaConfigPath)
	if err != nil {
		return err
	}
	if rpaCfg.API.Listen == "" || rpaCfg.API.ConsumerID == "" {
		return errors.New("rpa config api.listen and api.consumer_id are required")
	}
	token := strings.TrimSpace(os.Getenv("RPA_API_TOKEN"))
	if token == "" {
		return errors.New("RPA_API_TOKEN environment variable is required")
	}
	wfCfg, err := config.LoadFile(wechatConfigPath)
	if err != nil {
		return err
	}
	apiServer, err := accountapi.New(accountapi.Options{
		Runtime: rpaCfg,
		WeChat:  wfCfg,
		Token:   token,
		Logger:  logger,
	})
	if err != nil {
		return err
	}
	defer func() { _ = apiServer.Close() }()

	listener, err := net.Listen("tcp", rpaCfg.API.Listen)
	if err != nil {
		return fmt.Errorf("listen %s: %w", rpaCfg.API.Listen, err)
	}
	server := &http.Server{
		Handler:           apiServer.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errCh := make(chan error, 1)
	go func() {
		errCh <- server.Serve(listener)
	}()
	logger.Info("wechat account api listening", "address", listener.Addr().String())
	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return err
		}
		return nil
	}
}
