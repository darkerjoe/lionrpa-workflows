// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/accountapi
// +----------------------------------------------------------------------
// Package accountapi provides the HTTP API for WeChat execution accounts and
// their queued tasks. It exposes account CRUD, asynchronous QR login sessions,
// and task enqueue/list/get endpoints.
package accountapi

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/darkerjoe/liongo-modules/browser"
	"github.com/darkerjoe/lionrpa-workflows/wechat/config"
	"github.com/darkerjoe/lionrpa-workflows/wechat/videos/login"
	"github.com/darkerjoe/lionrpa/account"
	"github.com/darkerjoe/lionrpa/channel"
	coreconfig "github.com/darkerjoe/lionrpa/config"
	"github.com/darkerjoe/lionrpa/engine"
	"github.com/darkerjoe/lionrpa/human"
	"github.com/darkerjoe/lionrpa/netutil"
	"github.com/darkerjoe/lionrpa/task"
	"github.com/darkerjoe/lionrpa/web"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

const (
	sessionStarting     = "starting"
	sessionWaitingHuman = "waiting_human"
	sessionSucceeded    = "succeeded"
	sessionFailed       = "failed"

	maxBodyBytes = 1 << 20
)

// ConsumerCredential binds one service token to a consumer ID.
type ConsumerCredential struct {
	ID    string
	Token string
}

// Options configures the account API server. Consumers enables multi-consumer
// auth; Token + Runtime.API.ConsumerID is the legacy single-consumer path.
type Options struct {
	Runtime   coreconfig.File
	WeChat    config.File
	Token     string
	Consumers []ConsumerCredential
	Logger    *slog.Logger
}

// Server serves the account HTTP API.
type Server struct {
	runtime        coreconfig.File
	wechat         config.File
	store          *account.FileStore
	tasks          *task.FileStore
	locker         account.Locker
	credentials    map[[32]byte]string
	limiter        *rateLimiter
	audit          *auditLog
	trustedProxies netutil.TrustedProxies
	logger         *slog.Logger
	ctx            context.Context
	cancel         context.CancelFunc
	wg             sync.WaitGroup
	mu             sync.Mutex
	closed         bool
	sessions       map[string]*loginSession
}

type loginSession struct {
	ID            string
	AccountID     string
	ConsumerID    string
	State         string
	QRImageBase64 string
	LoginURL      string
	Message       string
	Error         string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type sessionView struct {
	SessionID     string `json:"session_id"`
	AccountID     string `json:"account_id"`
	State         string `json:"state"`
	QRImageBase64 string `json:"qr_image_base64,omitempty"`
	LoginURL      string `json:"login_url,omitempty"`
	Message       string `json:"message,omitempty"`
	Error         string `json:"error,omitempty"`
	UpdatedAt     string `json:"updated_at"`
}

type taskView struct {
	ID          string          `json:"id"`
	ConsumerID  string          `json:"consumer_id,omitempty"`
	Workflow    string          `json:"workflow"`
	Input       json.RawMessage `json:"input,omitempty"`
	Priority    int             `json:"priority,omitempty"`
	Status      task.Status     `json:"status"`
	Attempts    int             `json:"attempts"`
	MaxAttempts int             `json:"max_attempts"`
	RunAfter    time.Time       `json:"run_after,omitempty"`
	Output      json.RawMessage `json:"output,omitempty"`
	Human       json.RawMessage `json:"human,omitempty"`
	Error       string          `json:"error,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	StartedAt   *time.Time      `json:"started_at,omitempty"`
	FinishedAt  *time.Time      `json:"finished_at,omitempty"`
	Events      []task.Event    `json:"events,omitempty"`
}

type accountView struct {
	ID                string     `json:"id"`
	ConsumerID        string     `json:"consumer_id"`
	Platform          string     `json:"platform"`
	Product           string     `json:"product"`
	Label             string     `json:"label,omitempty"`
	ExternalAccountID string     `json:"external_account_id,omitempty"`
	Status            string     `json:"status"`
	LastLoginAt       *time.Time `json:"last_login_at,omitempty"`
	LastVerifiedAt    *time.Time `json:"last_verified_at,omitempty"`
	LastUsedAt        *time.Time `json:"last_used_at,omitempty"`
	LastCheckAt       *time.Time `json:"last_check_at,omitempty"`
	NextCheckAt       *time.Time `json:"next_check_at,omitempty"`
	ReauthRequiredAt  *time.Time `json:"reauth_required_at,omitempty"`
	LastAlertAt       *time.Time `json:"last_alert_at,omitempty"`
	CheckFailures     int        `json:"check_failures,omitempty"`
	FailureReason     string     `json:"failure_reason,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// New creates an account API server backed by the configured file store.
func New(opts Options) (*Server, error) {
	credentials := opts.Consumers
	if len(credentials) == 0 {
		if opts.Runtime.API.ConsumerID == "" {
			return nil, errors.New("accountapi: api.consumer_id is required")
		}
		token := strings.TrimSpace(opts.Token)
		if token == "" {
			return nil, errors.New("accountapi: API token is required")
		}
		credentials = []ConsumerCredential{{ID: opts.Runtime.API.ConsumerID, Token: token}}
	}
	credentialHashes := make(map[[32]byte]string, len(credentials))
	for _, credential := range credentials {
		id := strings.TrimSpace(credential.ID)
		token := strings.TrimSpace(credential.Token)
		if id == "" || token == "" {
			return nil, errors.New("accountapi: each consumer requires id and token")
		}
		credentialHashes[sha256.Sum256([]byte(token))] = id
	}
	if opts.Logger == nil {
		opts.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	trustedProxies, err := netutil.ParseTrustedProxies(opts.Runtime.API.TrustedProxies)
	if err != nil {
		return nil, fmt.Errorf("accountapi: trusted proxies: %w", err)
	}
	store, err := account.NewFileStore(opts.Runtime.Account.StoreRoot)
	if err != nil {
		return nil, fmt.Errorf("accountapi: open account store: %w", err)
	}
	var taskStore *task.FileStore
	if opts.Runtime.Tasks.StoreRoot != "" {
		taskStore, err = task.NewFileStore(opts.Runtime.Tasks.StoreRoot)
		if err != nil {
			_ = store.Close()
			return nil, fmt.Errorf("accountapi: open task store: %w", err)
		}
	}
	locker, err := account.NewFileLocker(opts.Runtime.Account.StoreRoot, account.FileLockerOptions{
		Lease:     opts.Runtime.Account.LockLease.Std(),
		Heartbeat: opts.Runtime.Account.LockHeartbeat.Std(),
	})
	if err != nil {
		if taskStore != nil {
			_ = taskStore.Close()
		}
		_ = store.Close()
		return nil, fmt.Errorf("accountapi: create account locker: %w", err)
	}
	audit, err := openAuditLog(opts.Runtime.API.AuditPath)
	if err != nil {
		if taskStore != nil {
			_ = taskStore.Close()
		}
		_ = store.Close()
		return nil, fmt.Errorf("accountapi: open audit log: %w", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Server{
		runtime:        opts.Runtime,
		wechat:         opts.WeChat,
		store:          store,
		tasks:          taskStore,
		locker:         locker,
		credentials:    credentialHashes,
		limiter:        newRateLimiter(opts.Runtime.API.RateLimitPerMinute),
		audit:          audit,
		trustedProxies: trustedProxies,
		logger:         opts.Logger,
		ctx:            ctx,
		cancel:         cancel,
		sessions:       make(map[string]*loginSession),
	}, nil
}

// Close cancels active login sessions and closes the account store.
func (s *Server) Close() error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
	s.cancel()
	s.wg.Wait()
	var errs []error
	if s.audit != nil {
		errs = append(errs, s.audit.Close())
	}
	if s.tasks != nil {
		errs = append(errs, s.tasks.Close())
	}
	if s.store != nil {
		errs = append(errs, s.store.Close())
	}
	return errors.Join(errs...)
}

// Handler returns an authenticated HTTP handler.
func (s *Server) Handler() http.Handler {
	data := http.NewServeMux()
	data.HandleFunc("POST /accounts", s.handleCreate)
	data.HandleFunc("GET /accounts", s.handleList)
	data.HandleFunc("GET /accounts/{id}", s.handleGet)
	data.HandleFunc("POST /accounts/{id}/login", s.handleStartLogin)
	data.HandleFunc("GET /accounts/{id}/login/{session}", s.handleLoginSession)
	data.HandleFunc("GET /accounts/{id}/business-accounts", s.handleListBusinessAccounts)
	data.HandleFunc("POST /accounts/{id}/business-accounts/select", s.handleSelectBusinessAccount)
	data.HandleFunc("POST /tasks", s.handleCreateTask)
	data.HandleFunc("GET /tasks", s.handleListTasks)
	data.HandleFunc("GET /tasks/{id}", s.handleGetTask)
	data.HandleFunc("POST /tasks/{id}/cancel", s.handleCancelTask)
	data.HandleFunc("POST /tasks/{id}/resume", s.handleResumeTask)
	data.HandleFunc("GET /tasks/{id}/events", s.handleTaskEvents)
	protected := s.authenticate(s.withAudit(s.rateLimit(data)))
	root := http.NewServeMux()
	root.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
	})
	root.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := s.store.Ping(r.Context()); err != nil {
			s.logger.Warn("account api readiness check failed", "component", "account_store", "error", err)
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{
				"status": "not_ready", "error": "account store unavailable",
			})
			return
		}
		if s.tasks != nil {
			if err := s.tasks.Ping(r.Context()); err != nil {
				s.logger.Warn("account api readiness check failed", "component", "task_store", "error", err)
				writeJSON(w, http.StatusServiceUnavailable, map[string]any{
					"status": "not_ready", "error": "task store unavailable",
				})
				return
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": "ready"})
	})
	root.Handle("/", protected)
	return root
}

func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := strings.TrimSpace(r.Header.Get("Authorization"))
		const prefix = "Bearer "
		if !strings.HasPrefix(header, prefix) {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		provided := strings.TrimSpace(strings.TrimPrefix(header, prefix))
		consumer, ok := s.credentials[sha256.Sum256([]byte(provided))]
		if !ok {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next.ServeHTTP(w, r.WithContext(withConsumer(r.Context(), consumer)))
	})
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Label    string `json:"label"`
		Platform string `json:"platform"`
		Product  string `json:"product"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if body.Platform == "" {
		body.Platform = "wechat"
	}
	if body.Product == "" {
		body.Product = "videos"
	}
	created, err := s.store.Create(r.Context(), account.CreateInput{
		ConsumerID: consumerID(r),
		Platform:   body.Platform,
		Product:    body.Product,
		Label:      body.Label,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, toAccountView(created))
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]accountView, 0, len(items))
	for _, item := range items {
		if item.ConsumerID == consumerID(r) {
			out = append(out, toAccountView(item))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	writeJSON(w, http.StatusOK, map[string]any{"accounts": out})
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	item, ok := s.lookupAccount(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, toAccountView(item))
}

func (s *Server) lookupAccount(w http.ResponseWriter, r *http.Request) (account.Account, bool) {
	item, err := s.store.Get(r.Context(), r.PathValue("id"))
	if errors.Is(err, account.ErrNotFound) || errors.Is(err, account.ErrInvalid) {
		writeError(w, http.StatusNotFound, "account not found")
		return account.Account{}, false
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return account.Account{}, false
	}
	if item.ConsumerID != consumerID(r) {
		writeError(w, http.StatusNotFound, "account not found")
		return account.Account{}, false
	}
	return item, true
}

func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	if s.tasks == nil {
		writeError(w, http.StatusServiceUnavailable, "task queue is not configured")
		return
	}
	var body struct {
		Workflow    string          `json:"workflow"`
		Input       json.RawMessage `json:"input"`
		Priority    int             `json:"priority"`
		MaxAttempts int             `json:"max_attempts"`
		RunAfter    time.Time       `json:"run_after"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(body.Workflow) == "" {
		writeError(w, http.StatusBadRequest, "workflow is required")
		return
	}
	if body.MaxAttempts < 0 {
		writeError(w, http.StatusBadRequest, "max_attempts must not be negative")
		return
	}
	if len(body.Input) == 0 {
		body.Input = json.RawMessage(`{}`)
	}
	var input struct {
		AccountID string `json:"account_id"`
	}
	if err := json.Unmarshal(body.Input, &input); err != nil {
		writeError(w, http.StatusBadRequest, "input must be a JSON object with account_id")
		return
	}
	if input.AccountID == "" {
		writeError(w, http.StatusBadRequest, "input.account_id is required")
		return
	}
	accountItem, err := s.store.Get(r.Context(), input.AccountID)
	if errors.Is(err, account.ErrNotFound) || errors.Is(err, account.ErrInvalid) {
		writeError(w, http.StatusNotFound, "account not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if accountItem.ConsumerID != consumerID(r) {
		writeError(w, http.StatusNotFound, "account not found")
		return
	}
	if accountItem.Status == account.StatusDisabled {
		writeError(w, http.StatusConflict, "account is disabled")
		return
	}
	item, err := s.tasks.Enqueue(r.Context(), task.NewTask{
		ConsumerID:  consumerID(r),
		Workflow:    body.Workflow,
		Input:       body.Input,
		Priority:    body.Priority,
		MaxAttempts: body.MaxAttempts,
		RunAfter:    body.RunAfter,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, toTaskView(item))
}

func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request) {
	if s.tasks == nil {
		writeError(w, http.StatusServiceUnavailable, "task queue is not configured")
		return
	}
	items, err := s.tasks.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]taskView, 0, len(items))
	for _, item := range items {
		if item.ConsumerID == consumerID(r) {
			out = append(out, toTaskView(item))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	writeJSON(w, http.StatusOK, map[string]any{"tasks": out})
}

func (s *Server) handleGetTask(w http.ResponseWriter, r *http.Request) {
	if s.tasks == nil {
		writeError(w, http.StatusServiceUnavailable, "task queue is not configured")
		return
	}
	item, err := s.tasks.Get(r.Context(), r.PathValue("id"))
	if errors.Is(err, task.ErrNotFound) {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if item.ConsumerID != consumerID(r) {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	writeJSON(w, http.StatusOK, toTaskView(item))
}

func (s *Server) handleCancelTask(w http.ResponseWriter, r *http.Request) {
	if s.tasks == nil {
		writeError(w, http.StatusServiceUnavailable, "task queue is not configured")
		return
	}
	item, err := s.tasks.Get(r.Context(), r.PathValue("id"))
	if errors.Is(err, task.ErrNotFound) {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	if errors.Is(err, task.ErrInvalid) {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if item.ConsumerID != consumerID(r) {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	cancelled, err := s.tasks.Cancel(r.Context(), item.ID)
	if errors.Is(err, task.ErrNotFound) || errors.Is(err, task.ErrInvalid) {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	if errors.Is(err, task.ErrNotCancellable) {
		writeError(w, http.StatusConflict, "task is running or already finished")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toTaskView(cancelled))
}

func (s *Server) handleResumeTask(w http.ResponseWriter, r *http.Request) {
	if s.tasks == nil {
		writeError(w, http.StatusServiceUnavailable, "task queue is not configured")
		return
	}
	item, err := s.tasks.Get(r.Context(), r.PathValue("id"))
	if errors.Is(err, task.ErrNotFound) || errors.Is(err, task.ErrInvalid) {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if item.ConsumerID != consumerID(r) {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	resumed, err := s.tasks.Resume(r.Context(), item.ID)
	if errors.Is(err, task.ErrNotFound) || errors.Is(err, task.ErrInvalid) {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	if errors.Is(err, task.ErrNotResumable) {
		writeError(w, http.StatusConflict, "task is not waiting for human input")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toTaskView(resumed))
}

func (s *Server) handleTaskEvents(w http.ResponseWriter, r *http.Request) {
	if s.tasks == nil {
		writeError(w, http.StatusServiceUnavailable, "task queue is not configured")
		return
	}
	item, err := s.tasks.Get(r.Context(), r.PathValue("id"))
	if errors.Is(err, task.ErrNotFound) || errors.Is(err, task.ErrInvalid) {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if item.ConsumerID != consumerID(r) {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": item.Events})
}

func (s *Server) handleStartLogin(w http.ResponseWriter, r *http.Request) {
	item, ok := s.lookupAccount(w, r)
	if !ok {
		return
	}
	var loginRequest struct {
		VideoAccountName string `json:"video_account_name"`
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(string(body)) != "" {
		if err := json.Unmarshal(body, &loginRequest); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
	}
	if item.Status == account.StatusDisabled {
		writeError(w, http.StatusConflict, "account is disabled")
		return
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		writeError(w, http.StatusServiceUnavailable, "server is shutting down")
		return
	}
	for _, existing := range s.sessions {
		if existing.AccountID == item.ID && (existing.State == sessionStarting || existing.State == sessionWaitingHuman) {
			s.mu.Unlock()
			writeError(w, http.StatusConflict, "login already in progress")
			return
		}
	}
	sessionID, err := newSessionID()
	if err != nil {
		s.mu.Unlock()
		writeError(w, http.StatusInternalServerError, "unable to create login session")
		return
	}
	now := time.Now().UTC()
	session := &loginSession{
		ID:         sessionID,
		AccountID:  item.ID,
		ConsumerID: consumerID(r),
		State:      sessionStarting,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	s.sessions[sessionID] = session
	s.wg.Add(1)
	s.mu.Unlock()
	go func() {
		defer s.wg.Done()
		if err := s.runLogin(session, item, strings.TrimSpace(loginRequest.VideoAccountName)); err != nil {
			s.finishSession(sessionID, sessionFailed, err.Error())
			return
		}
	}()

	writeJSON(w, http.StatusAccepted, map[string]any{
		"session_id": sessionID,
		"account_id": item.ID,
		"state":      sessionStarting,
	})
}

func (s *Server) handleLoginSession(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	session, ok := s.sessions[r.PathValue("session")]
	var view sessionView
	if ok && session.AccountID == r.PathValue("id") && session.ConsumerID == consumerID(r) {
		view = sessionView{
			SessionID:     session.ID,
			AccountID:     session.AccountID,
			State:         session.State,
			QRImageBase64: session.QRImageBase64,
			LoginURL:      session.LoginURL,
			Message:       session.Message,
			Error:         session.Error,
			UpdatedAt:     session.UpdatedAt.UTC().Format(time.RFC3339),
		}
	} else {
		ok = false
	}
	s.mu.Unlock()
	if !ok {
		writeError(w, http.StatusNotFound, "login session not found")
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) runLogin(session *loginSession, item account.Account, videoAccountName string) error {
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
		return fmt.Errorf("create browser manager: %w", err)
	}
	defer func() { _ = manager.Close() }()

	accountManager, err := web.LoadAccounts(s.ctx, s.store, manager)
	if err != nil {
		return err
	}
	webChannel, err := web.New(manager, web.Options{Accounts: accountManager, AccountLocker: s.locker})
	if err != nil {
		return err
	}
	var loginWorkflow rpaflow.Workflow
	if item.Product == storeShopProduct {
		storeLogin, storeLoginErr := s.wechat.StoreLoginWorkflow()
		if storeLoginErr != nil {
			return storeLoginErr
		}
		loginWorkflow = storeLogin
	} else {
		videoLogin, videoLoginErr := login.NewWithOptions(s.wechat.LoginOptions())
		if videoLoginErr != nil {
			return videoLoginErr
		}
		loginWorkflow = videoLogin
	}
	handler := &sessionHumanHandler{server: s, sessionID: session.ID}
	eng, err := engine.New(engine.Options{
		Channels:  []channel.Channel{webChannel},
		Workflows: []rpaflow.Workflow{loginWorkflow},
		Human:     handler,
	})
	if err != nil {
		return err
	}
	inputValues := map[string]string{"account_id": item.ID}
	if strings.TrimSpace(videoAccountName) != "" {
		inputValues["video_account_name"] = strings.TrimSpace(videoAccountName)
	}
	input, err := json.Marshal(inputValues)
	if err != nil {
		return err
	}
	result, err := eng.Run(s.ctx, loginWorkflow.Name(), input)
	if err != nil {
		now := time.Now().UTC()
		item.LastCheckAt = &now
		item.FailureReason = "login_error"
		_, _ = s.store.Update(context.Background(), item)
		return err
	}
	now := time.Now().UTC()
	item.LastCheckAt = &now
	switch result.Status {
	case rpaflow.StatusSucceeded:
		item.Status = account.StatusActive
		item.LastLoginAt = &now
		item.LastVerifiedAt = &now
		item.NextCheckAt = nil
		item.ReauthRequiredAt = nil
		item.CheckFailures = 0
		item.FailureReason = ""
		if item.Product == storeShopProduct {
			if current := currentBusinessAccountID(result.Output); current != "" {
				item.ExternalAccountID = current
			}
		}
		if _, err := s.store.Update(context.Background(), item); err != nil {
			return err
		}
		s.finishSession(session.ID, sessionSucceeded, "")
		return nil
	case rpaflow.StatusNeedsHuman:
		item.FailureReason = "login_required"
		if item.Status != account.StatusPendingLogin {
			item.Status = account.StatusReauthRequired
			item.ReauthRequiredAt = &now
		}
		_, _ = s.store.Update(context.Background(), item)
		s.finishSession(session.ID, sessionFailed, "login was not completed")
		return nil
	default:
		item.FailureReason = "login_failed"
		_, _ = s.store.Update(context.Background(), item)
		s.finishSession(session.ID, sessionFailed, fmt.Sprintf("login status %q", result.Status))
		return nil
	}
}

type sessionHumanHandler struct {
	server    *Server
	sessionID string
}

func (h *sessionHumanHandler) Request(ctx context.Context, req human.Request) (human.Response, error) {
	if err := ctx.Err(); err != nil {
		return human.Response{}, err
	}
	var data struct {
		URL         string `json:"url"`
		ImageBase64 string `json:"image_base64"`
		MediaType   string `json:"media_type"`
	}
	_ = json.Unmarshal(req.Data, &data)
	if data.ImageBase64 != "" {
		if _, err := base64.StdEncoding.DecodeString(data.ImageBase64); err != nil {
			return human.Response{}, err
		}
	}
	h.server.mu.Lock()
	if session, ok := h.server.sessions[h.sessionID]; ok {
		session.State = sessionWaitingHuman
		session.QRImageBase64 = data.ImageBase64
		session.LoginURL = data.URL
		session.Message = req.Prompt
		session.UpdatedAt = time.Now().UTC()
	}
	h.server.mu.Unlock()
	return human.Response{}, nil
}

func (s *Server) finishSession(id, state, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if session, ok := s.sessions[id]; ok {
		session.State = state
		session.Error = message
		session.UpdatedAt = time.Now().UTC()
	}
}

func toTaskView(item task.Task) taskView {
	return taskView{
		ID:          item.ID,
		ConsumerID:  item.ConsumerID,
		Workflow:    item.Workflow,
		Input:       item.Input,
		Priority:    item.Priority,
		Status:      item.Status,
		Attempts:    item.Attempts,
		MaxAttempts: item.MaxAttempts,
		RunAfter:    item.RunAfter,
		Output:      item.Output,
		Human:       item.Human,
		Error:       item.Error,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
		StartedAt:   item.StartedAt,
		FinishedAt:  item.FinishedAt,
		Events:      item.Events,
	}
}

func toAccountView(item account.Account) accountView {
	return accountView{
		ID:                item.ID,
		ConsumerID:        item.ConsumerID,
		Platform:          item.Platform,
		Product:           item.Product,
		Label:             item.Label,
		ExternalAccountID: item.ExternalAccountID,
		Status:            string(item.Status),
		LastLoginAt:       item.LastLoginAt,
		LastVerifiedAt:    item.LastVerifiedAt,
		LastUsedAt:        item.LastUsedAt,
		LastCheckAt:       item.LastCheckAt,
		NextCheckAt:       item.NextCheckAt,
		ReauthRequiredAt:  item.ReauthRequiredAt,
		LastAlertAt:       item.LastAlertAt,
		CheckFailures:     item.CheckFailures,
		FailureReason:     item.FailureReason,
		CreatedAt:         item.CreatedAt,
		UpdatedAt:         item.UpdatedAt,
	}
}

func newSessionID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return "login-" + hex.EncodeToString(raw[:]), nil
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	body := http.MaxBytesReader(w, r.Body, maxBodyBytes)
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return fmt.Errorf("invalid JSON body: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return errors.New("unexpected trailing JSON value")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
