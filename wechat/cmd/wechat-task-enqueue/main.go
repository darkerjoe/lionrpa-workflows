// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/cmd/wechat-task-enqueue
// +----------------------------------------------------------------------
// Command wechat-task-enqueue adds one workflow task to the file task queue.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	coreconfig "github.com/darkerjoe/lionrpa/config"
	"github.com/darkerjoe/lionrpa/task"
)

func main() {
	rpaConfigPath := flag.String("rpa-config", "", "path to RPA runtime JSON config")
	workflowName := flag.String("workflow", "", "registered workflow name")
	inputJSON := flag.String("input", "{}", "workflow input JSON")
	inputFile := flag.String("input-file", "", "path to workflow input JSON; overrides -input")
	maxAttempts := flag.Int("max-attempts", 1, "maximum attempts")
	delay := flag.Duration("delay", 0, "delay before the task may run")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if err := run(*rpaConfigPath, *workflowName, *inputJSON, *inputFile, *maxAttempts, *delay); err != nil {
		logger.Error("task enqueue failed", "error", err)
		os.Exit(1)
	}
}

func run(rpaConfigPath, workflowName, inputJSON, inputFile string, maxAttempts int, delay time.Duration) error {
	if rpaConfigPath == "" || strings.TrimSpace(workflowName) == "" {
		return errors.New("-rpa-config and -workflow are required")
	}
	if delay < 0 {
		return errors.New("-delay must not be negative")
	}
	rpaCfg, err := coreconfig.LoadFile(rpaConfigPath)
	if err != nil {
		return err
	}
	if rpaCfg.Tasks.StoreRoot == "" {
		return errors.New("rpa config tasks.store_root is required")
	}
	raw := []byte(inputJSON)
	if inputFile != "" {
		raw, err = os.ReadFile(inputFile)
		if err != nil {
			return fmt.Errorf("read input file: %w", err)
		}
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	raw = []byte(strings.TrimSpace(string(raw)))
	if len(raw) == 0 {
		raw = []byte("{}")
	}
	if !json.Valid(raw) {
		return errors.New("task input is not valid JSON")
	}
	store, err := task.NewFileStore(rpaCfg.Tasks.StoreRoot)
	if err != nil {
		return fmt.Errorf("open task store: %w", err)
	}
	defer func() { _ = store.Close() }()
	item, err := store.Enqueue(context.Background(), task.NewTask{
		Workflow:    workflowName,
		Input:       raw,
		MaxAttempts: maxAttempts,
		RunAfter:    time.Now().Add(delay),
	})
	if err != nil {
		return err
	}
	fmt.Printf("task enqueued: %s\n", item.ID)
	fmt.Printf("workflow: %s\n", item.Workflow)
	fmt.Printf("max_attempts: %d\n", item.MaxAttempts)
	fmt.Printf("status: %s\n", item.Status)
	return nil
}
