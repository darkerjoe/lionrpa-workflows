// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: xiaohongshu/notes/search/workflow
// +----------------------------------------------------------------------
package search

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/darkerjoe/lionrpa-workflows/xiaohongshu/internal/platform"
	"github.com/darkerjoe/lionrpa/channel"
	"github.com/darkerjoe/lionrpa/human"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

const (
	defaultChannelName        = "web"
	defaultSearchURL          = "https://www.xiaohongshu.com/search_result"
	defaultCardSelector       = ".note-item"
	defaultTitleSelector      = ".title"
	defaultAuthorNameSelector = ".author .name"
	defaultAuthorLinkSelector = ".author"
	defaultTimeSelector       = ".time"
	defaultLikeSelector       = ".like-wrapper .count"
	defaultCoverSelector      = "a.cover img"
	defaultLinkSelector       = "a.cover"
	defaultVideoMarker        = ".play-icon"
	defaultNoteURLBase        = "https://www.xiaohongshu.com/explore/"
	defaultAuthorURLBase      = "https://www.xiaohongshu.com/user/profile/"
	defaultMaxItems           = 20
	defaultMaxAllowedItems    = 100
	defaultMaxScrolls         = 20
)

// Options configures public Xiaohongshu search.
type Options struct {
	ChannelName        string
	SearchURL          string
	CardSelector       string
	TitleSelector      string
	AuthorNameSelector string
	AuthorLinkSelector string
	TimeSelector       string
	LikeSelector       string
	CoverSelector      string
	LinkSelector       string
	VideoMarker        string
	NoteURLBase        string
	AuthorURLBase      string
	UITimeout          time.Duration
	PollInterval       time.Duration
	ScrollWait         time.Duration
	MaxScrolls         int
	CookiePersistTTL   time.Duration
	DefaultMaxItems    int
	MaxAllowedItems    int
}

// DefaultOptions returns production search defaults for the current XHS DOM.
func DefaultOptions() Options {
	return Options{
		ChannelName:        defaultChannelName,
		SearchURL:          defaultSearchURL,
		CardSelector:       defaultCardSelector,
		TitleSelector:      defaultTitleSelector,
		AuthorNameSelector: defaultAuthorNameSelector,
		AuthorLinkSelector: defaultAuthorLinkSelector,
		TimeSelector:       defaultTimeSelector,
		LikeSelector:       defaultLikeSelector,
		CoverSelector:      defaultCoverSelector,
		LinkSelector:       defaultLinkSelector,
		VideoMarker:        defaultVideoMarker,
		NoteURLBase:        defaultNoteURLBase,
		AuthorURLBase:      defaultAuthorURLBase,
		UITimeout:          60 * time.Second,
		PollInterval:       500 * time.Millisecond,
		ScrollWait:         2 * time.Second,
		MaxScrolls:         defaultMaxScrolls,
		CookiePersistTTL:   168 * time.Hour,
		DefaultMaxItems:    defaultMaxItems,
		MaxAllowedItems:    defaultMaxAllowedItems,
	}
}

func (o Options) withDefaults() Options {
	d := DefaultOptions()
	if o.ChannelName == "" {
		o.ChannelName = d.ChannelName
	}
	if o.SearchURL == "" {
		o.SearchURL = d.SearchURL
	}
	if o.CardSelector == "" {
		o.CardSelector = d.CardSelector
	}
	if o.TitleSelector == "" {
		o.TitleSelector = d.TitleSelector
	}
	if o.AuthorNameSelector == "" {
		o.AuthorNameSelector = d.AuthorNameSelector
	}
	if o.AuthorLinkSelector == "" {
		o.AuthorLinkSelector = d.AuthorLinkSelector
	}
	if o.TimeSelector == "" {
		o.TimeSelector = d.TimeSelector
	}
	if o.LikeSelector == "" {
		o.LikeSelector = d.LikeSelector
	}
	if o.CoverSelector == "" {
		o.CoverSelector = d.CoverSelector
	}
	if o.LinkSelector == "" {
		o.LinkSelector = d.LinkSelector
	}
	if o.VideoMarker == "" {
		o.VideoMarker = d.VideoMarker
	}
	if o.NoteURLBase == "" {
		o.NoteURLBase = d.NoteURLBase
	}
	if o.AuthorURLBase == "" {
		o.AuthorURLBase = d.AuthorURLBase
	}
	if o.UITimeout <= 0 {
		o.UITimeout = d.UITimeout
	}
	if o.PollInterval <= 0 {
		o.PollInterval = d.PollInterval
	}
	if o.ScrollWait <= 0 {
		o.ScrollWait = d.ScrollWait
	}
	if o.MaxScrolls <= 0 {
		o.MaxScrolls = d.MaxScrolls
	}
	if o.CookiePersistTTL <= 0 {
		o.CookiePersistTTL = d.CookiePersistTTL
	}
	if o.DefaultMaxItems == 0 {
		o.DefaultMaxItems = d.DefaultMaxItems
	}
	if o.MaxAllowedItems == 0 {
		o.MaxAllowedItems = d.MaxAllowedItems
	}
	return o
}

func (o Options) validate() error {
	if o.ChannelName == "" || o.SearchURL == "" || o.CardSelector == "" || o.TitleSelector == "" ||
		o.AuthorNameSelector == "" || o.AuthorLinkSelector == "" || o.TimeSelector == "" ||
		o.LikeSelector == "" || o.CoverSelector == "" || o.LinkSelector == "" ||
		o.VideoMarker == "" || o.NoteURLBase == "" || o.AuthorURLBase == "" {
		return errors.New("xiaohongshu search: url and selector options must not be empty")
	}
	if o.UITimeout <= 0 || o.PollInterval <= 0 || o.ScrollWait <= 0 || o.MaxScrolls <= 0 ||
		o.CookiePersistTTL <= 0 || o.DefaultMaxItems <= 0 || o.MaxAllowedItems <= 0 {
		return errors.New("xiaohongshu search: timing and limit options must be positive")
	}
	if o.DefaultMaxItems > o.MaxAllowedItems {
		return errors.New("xiaohongshu search: default_max_items must not exceed max_allowed_items")
	}
	return nil
}

// SearchWorkflow searches public Xiaohongshu notes.
type SearchWorkflow struct {
	opts Options
}

// New returns the search workflow with current production defaults.
func New() *SearchWorkflow {
	return &SearchWorkflow{opts: DefaultOptions()}
}

// NewWithOptions validates and builds a search workflow.
func NewWithOptions(opts Options) (*SearchWorkflow, error) {
	opts = opts.withDefaults()
	if err := opts.validate(); err != nil {
		return nil, err
	}
	return &SearchWorkflow{opts: opts}, nil
}

// Name identifies the workflow.
func (w *SearchWorkflow) Name() string { return "xiaohongshu.notes.search" }

// Version identifies the workflow revision.
func (w *SearchWorkflow) Version() string { return "0.1.0" }

// Description explains what the workflow does.
func (w *SearchWorkflow) Description() string {
	return "按关键词搜索小红书公开笔记并输出搜索结果"
}

// Maturity marks this workflow as experimental.
func (w *SearchWorkflow) Maturity() rpaflow.Maturity { return rpaflow.MaturityExperimental }

// Risk declares required capabilities.
func (w *SearchWorkflow) Risk() rpaflow.Risk {
	return rpaflow.Risk{
		Level:        rpaflow.RiskMedium,
		Capabilities: []string{"web", "read"},
		Description:  "读取小红书公开搜索结果；不写入平台",
	}
}

// InputSchema returns the JSON Schema.
func (w *SearchWorkflow) InputSchema() json.RawMessage { return inputSchema }

// Run implements the workflow contract.
func (w *SearchWorkflow) Run(
	ctx context.Context,
	env rpaflow.Environment,
	raw json.RawMessage,
) (rpaflow.Result, error) {
	var input Input
	if err := json.Unmarshal(raw, &input); err != nil {
		return failed(errors.New("invalid input"))
	}
	if err := w.prepareInput(&input); err != nil {
		return failed(err)
	}
	operationTimeout := w.opts.UITimeout + w.opts.ScrollWait*time.Duration(w.opts.MaxScrolls) + time.Minute
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	session, err := env.Open(ctx, w.opts.ChannelName, channel.OpenOptions{AccountID: input.AccountID})
	if err != nil {
		return failed(fmt.Errorf("open %s channel: %w", w.opts.ChannelName, err))
	}
	defer func() { _ = session.Close() }()
	page := platform.NewPage(session)
	_ = page.PersistCookies(ctx, []string{"https://www.xiaohongshu.com"}, w.opts.CookiePersistTTL)
	target, err := w.searchURL(input.Keyword)
	if err != nil {
		return failed(err)
	}
	if err := page.Navigate(ctx, target); err != nil {
		return failed(fmt.Errorf("open search page: %w", err))
	}
	loginWall, noResults, err := w.waitForSearch(ctx, page)
	if err != nil {
		return failed(err)
	}
	if loginWall {
		request, reqErr := loginRequest(ctx, page)
		if reqErr != nil {
			return failed(reqErr)
		}
		return rpaflow.Result{Status: rpaflow.StatusNeedsHuman, Human: request}, nil
	}
	items := make([]Item, 0, input.MaxItems)
	seen := make(map[string]bool)
	if !noResults {
		for scroll := 0; scroll <= w.opts.MaxScrolls; scroll++ {
			current, evalErr := w.readCards(ctx, page)
			if evalErr != nil {
				return failed(evalErr)
			}
			before := len(items)
			for _, item := range current {
				if item.PlatformID == "" || seen[item.PlatformID] {
					continue
				}
				seen[item.PlatformID] = true
				items = append(items, item)
				if len(items) >= input.MaxItems {
					break
				}
			}
			if len(items) >= input.MaxItems || scroll == w.opts.MaxScrolls {
				break
			}
			scrollScript := fmt.Sprintf(`(() => {
				window.scrollTo(0, document.documentElement.scrollHeight);
				return document.querySelectorAll(%q).length;
			})()`, w.opts.CardSelector)
			_, _ = page.Eval(ctx, scrollScript)
			select {
			case <-ctx.Done():
				return failed(ctx.Err())
			case <-time.After(w.opts.ScrollWait):
			}
			after, evalErr := w.readCards(ctx, page)
			if evalErr != nil {
				return failed(evalErr)
			}
			if len(items) == before && len(after) <= len(current) {
				// Keep one retry for lazy-loaded results before stopping.
				if scroll+1 < w.opts.MaxScrolls {
					_, _ = page.Eval(ctx, scrollScript)
					select {
					case <-ctx.Done():
						return failed(ctx.Err())
					case <-time.After(w.opts.ScrollWait):
					}
					next, nextErr := w.readCards(ctx, page)
					if nextErr != nil {
						return failed(nextErr)
					}
					if len(next) <= len(current) {
						break
					}
				} else {
					break
				}
			}
		}
	}
	output := Output{
		Keyword:      input.Keyword,
		SourceURL:    page.URL(ctx),
		CapturedAt:   time.Now().UTC(),
		VisibleCount: len(items),
		Truncated:    len(items) >= input.MaxItems,
		Items:        items,
	}
	if output.Items == nil {
		output.Items = []Item{}
	}
	data, err := json.Marshal(output)
	if err != nil {
		return rpaflow.Result{}, err
	}
	return rpaflow.Result{Status: rpaflow.StatusSucceeded, Output: data}, nil
}

func (w *SearchWorkflow) prepareInput(input *Input) error {
	input.AccountID = strings.TrimSpace(input.AccountID)
	input.Keyword = strings.TrimSpace(input.Keyword)
	if input.AccountID == "" {
		return errors.New("account_id is required")
	}
	if input.Keyword == "" {
		return errors.New("keyword is required")
	}
	if input.MaxItems <= 0 {
		input.MaxItems = w.opts.DefaultMaxItems
	}
	if input.MaxItems > w.opts.MaxAllowedItems {
		return fmt.Errorf("max_items must be at most %d", w.opts.MaxAllowedItems)
	}
	return nil
}

func (w *SearchWorkflow) searchURL(keyword string) (string, error) {
	parsed, err := url.Parse(w.opts.SearchURL)
	if err != nil {
		return "", fmt.Errorf("invalid search_url: %w", err)
	}
	query := parsed.Query()
	query.Set("keyword", keyword)
	query.Set("source", "web_search_result_notes")
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

func (w *SearchWorkflow) waitForSearch(ctx context.Context, page *platform.Page) (bool, bool, error) {
	script := fmt.Sprintf(`(() => {
		const login = !!document.querySelector('.login-container, .login-modal, .login-modal-wrapper') ||
			location.pathname === '/login';
		const cards = document.querySelectorAll(%q).length;
		const text = document.body ? (document.body.innerText || '') : '';
		const noResults = /暂无搜索结果|没有找到|暂无相关|换个词试试/.test(text);
		return {login, cards, noResults};
	})()`, w.opts.CardSelector)
	deadline := time.Now().Add(w.opts.UITimeout)
	for {
		raw, err := page.Eval(ctx, script)
		if err == nil {
			var state struct {
				Login     bool `json:"login"`
				Cards     int  `json:"cards"`
				NoResults bool `json:"noResults"`
			}
			if decodeErr := decodeResult(raw, &state); decodeErr == nil {
				if state.Cards > 0 {
					return false, false, nil
				}
				if state.Login {
					return true, false, nil
				}
				if state.NoResults {
					return false, true, nil
				}
			}
		}
		if time.Now().After(deadline) {
			return false, false, errors.New("search results did not appear in time")
		}
		select {
		case <-ctx.Done():
			return false, false, ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func (w *SearchWorkflow) readCards(ctx context.Context, page *platform.Page) ([]Item, error) {
	script := fmt.Sprintf(`(() => {
		const cards = [...document.querySelectorAll(%q)];
		return cards.map((card) => {
			const id = card.getAttribute('data-note-id') ||
				(card.querySelector('a[href^="/explore/"]')?.getAttribute('href') || '').split('/').pop() || '';
			const title = (card.querySelector(%q)?.innerText || '').trim();
			const authorLink = card.querySelector(%q);
			const author = (card.querySelector(%q)?.innerText || '').trim();
			const authorHref = authorLink ? authorLink.href : '';
			const authorMatch = authorHref.match(/\/user\/profile\/([^/?#]+)/);
			const authorID = authorMatch ? authorMatch[1] : '';
			const timeText = (card.querySelector(%q)?.innerText || '').trim();
			const likes = (card.querySelector(%q)?.innerText || '').trim();
			const cover = card.querySelector(%q);
			const link = card.querySelector(%q);
			const access = link ? link.href : '';
			let token = '';
			try { token = new URL(access).searchParams.get('xsec_token') || ''; } catch (e) {}
			const image = cover ? (cover.getAttribute('src') || '') : '';
			return {
				platform_id: id,
				title: title,
				author: author,
				author_id: authorID,
				author_url: authorID ? %q + authorID : '',
				published_at_text: timeText,
				likes: likes,
				media_type: card.querySelector(%q) ? 'video' : 'image',
				cover_url: image,
				url: id ? %q + id : '',
				access_url: access,
				xsec_token: token
			};
		});
	})()`, w.opts.CardSelector, w.opts.TitleSelector, w.opts.AuthorLinkSelector,
		w.opts.AuthorNameSelector, w.opts.TimeSelector, w.opts.LikeSelector, w.opts.CoverSelector,
		w.opts.LinkSelector, w.opts.AuthorURLBase, w.opts.VideoMarker, w.opts.NoteURLBase)
	raw, err := page.Eval(ctx, script)
	if err != nil {
		return nil, err
	}
	var items []Item
	if err := decodeResult(raw, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func loginRequest(ctx context.Context, page *platform.Page) (*human.Request, error) {
	screenshot, err := page.Screenshot(ctx)
	if err != nil {
		return &human.Request{Kind: human.KindOther, Prompt: "请登录小红书后重试搜索。"}, nil
	}
	data, _ := json.Marshal(platform.LoginRequestData{
		URL:         page.URL(ctx),
		ImageBase64: base64.StdEncoding.EncodeToString(screenshot),
		MediaType:   "image/png",
	})
	return &human.Request{Kind: human.KindOther, Prompt: "请登录小红书后重试搜索。", Data: data}, nil
}

func decodeResult(raw any, target any) error {
	encoded, err := json.Marshal(raw)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, target)
}

func failed(err error) (rpaflow.Result, error) {
	return rpaflow.Result{Status: rpaflow.StatusFailed}, err
}
