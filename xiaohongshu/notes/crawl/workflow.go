// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: xiaohongshu/notes/crawl/workflow
// +----------------------------------------------------------------------
package crawl

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/darkerjoe/lionrpa-workflows/xiaohongshu/internal/platform"
	"github.com/darkerjoe/lionrpa/channel"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

const (
	defaultChannelName         = "web"
	defaultHomeURL             = "https://creator.xiaohongshu.com/new/home"
	defaultNotesURL            = "https://creator.xiaohongshu.com/new/note-manager"
	defaultLoginURL            = "https://creator.xiaohongshu.com/login"
	defaultProfileNameSelector = ".name-box"
	defaultProfileDescSelector = ".description-text"
	defaultProfileStatSelector = ".relation-link, .static.description-text > div"
	defaultNoteCardSelector    = ".note-card"
	defaultNoteTitleSelector   = ".note-card__title"
	defaultNoteTimeSelector    = ".note-card__time"
	defaultNoteStatSelector    = ".note-card__stat"
	defaultNoteCoverSelector   = ".note-card__media img"
	defaultNotePlaySelector    = ".play_time"
	defaultNoteListScroller    = ".content"
	defaultNoteURLBase         = "https://www.xiaohongshu.com/explore/"
	defaultMaxItems            = 50
	maxAllowedItems            = 100
	defaultScrolls             = 20
)

// Options configures Xiaohongshu creator-page crawling.
type Options struct {
	ChannelName         string
	HomeURL             string
	NotesURL            string
	LoginURL            string
	ProfileNameSelector string
	ProfileDescSelector string
	ProfileStatSelector string
	NoteCardSelector    string
	NoteTitleSelector   string
	NoteTimeSelector    string
	NoteStatSelector    string
	NoteCoverSelector   string
	NotePlaySelector    string
	NoteListScroller    string
	NoteURLBase         string
	UITimeout           time.Duration
	LoginWait           time.Duration
	PollInterval        time.Duration
	ScrollWait          time.Duration
	MaxScrolls          int
	CookiePersistTTL    time.Duration
	DefaultMaxItems     int
	MaxAllowedItems     int
}

// DefaultOptions returns production defaults for current creator-platform DOM.
func DefaultOptions() Options {
	return Options{
		ChannelName:         defaultChannelName,
		HomeURL:             defaultHomeURL,
		NotesURL:            defaultNotesURL,
		LoginURL:            defaultLoginURL,
		ProfileNameSelector: defaultProfileNameSelector,
		ProfileDescSelector: defaultProfileDescSelector,
		ProfileStatSelector: defaultProfileStatSelector,
		NoteCardSelector:    defaultNoteCardSelector,
		NoteTitleSelector:   defaultNoteTitleSelector,
		NoteTimeSelector:    defaultNoteTimeSelector,
		NoteStatSelector:    defaultNoteStatSelector,
		NoteCoverSelector:   defaultNoteCoverSelector,
		NotePlaySelector:    defaultNotePlaySelector,
		NoteListScroller:    defaultNoteListScroller,
		NoteURLBase:         defaultNoteURLBase,
		UITimeout:           60 * time.Second,
		LoginWait:           2 * time.Minute,
		PollInterval:        time.Second,
		ScrollWait:          2 * time.Second,
		MaxScrolls:          defaultScrolls,
		CookiePersistTTL:    168 * time.Hour,
		DefaultMaxItems:     defaultMaxItems,
		MaxAllowedItems:     maxAllowedItems,
	}
}

func (o Options) withDefaults() Options {
	defaults := DefaultOptions()
	if o.ChannelName == "" {
		o.ChannelName = defaults.ChannelName
	}
	if o.HomeURL == "" {
		o.HomeURL = defaults.HomeURL
	}
	if o.NotesURL == "" {
		o.NotesURL = defaults.NotesURL
	}
	if o.LoginURL == "" {
		o.LoginURL = defaults.LoginURL
	}
	if o.ProfileNameSelector == "" {
		o.ProfileNameSelector = defaults.ProfileNameSelector
	}
	if o.ProfileDescSelector == "" {
		o.ProfileDescSelector = defaults.ProfileDescSelector
	}
	if o.ProfileStatSelector == "" {
		o.ProfileStatSelector = defaults.ProfileStatSelector
	}
	if o.NoteCardSelector == "" {
		o.NoteCardSelector = defaults.NoteCardSelector
	}
	if o.NoteTitleSelector == "" {
		o.NoteTitleSelector = defaults.NoteTitleSelector
	}
	if o.NoteTimeSelector == "" {
		o.NoteTimeSelector = defaults.NoteTimeSelector
	}
	if o.NoteStatSelector == "" {
		o.NoteStatSelector = defaults.NoteStatSelector
	}
	if o.NoteCoverSelector == "" {
		o.NoteCoverSelector = defaults.NoteCoverSelector
	}
	if o.NotePlaySelector == "" {
		o.NotePlaySelector = defaults.NotePlaySelector
	}
	if o.NoteListScroller == "" {
		o.NoteListScroller = defaults.NoteListScroller
	}
	if o.NoteURLBase == "" {
		o.NoteURLBase = defaults.NoteURLBase
	}
	if o.UITimeout <= 0 {
		o.UITimeout = defaults.UITimeout
	}
	if o.LoginWait <= 0 {
		o.LoginWait = defaults.LoginWait
	}
	if o.PollInterval <= 0 {
		o.PollInterval = defaults.PollInterval
	}
	if o.ScrollWait <= 0 {
		o.ScrollWait = defaults.ScrollWait
	}
	if o.MaxScrolls <= 0 {
		o.MaxScrolls = defaults.MaxScrolls
	}
	if o.CookiePersistTTL <= 0 {
		o.CookiePersistTTL = defaults.CookiePersistTTL
	}
	if o.DefaultMaxItems == 0 {
		o.DefaultMaxItems = defaults.DefaultMaxItems
	}
	if o.MaxAllowedItems == 0 {
		o.MaxAllowedItems = defaults.MaxAllowedItems
	}
	return o
}

func (o Options) validate() error {
	if o.ChannelName == "" || o.HomeURL == "" || o.NotesURL == "" || o.LoginURL == "" ||
		o.ProfileNameSelector == "" || o.ProfileDescSelector == "" || o.ProfileStatSelector == "" ||
		o.NoteCardSelector == "" || o.NoteTitleSelector == "" || o.NoteTimeSelector == "" ||
		o.NoteStatSelector == "" || o.NoteCoverSelector == "" || o.NotePlaySelector == "" ||
		o.NoteListScroller == "" || o.NoteURLBase == "" {
		return errors.New("xiaohongshu crawl: url and selector options must not be empty")
	}
	if o.UITimeout <= 0 || o.LoginWait <= 0 || o.PollInterval <= 0 || o.ScrollWait <= 0 ||
		o.CookiePersistTTL <= 0 || o.MaxScrolls <= 0 || o.DefaultMaxItems <= 0 || o.MaxAllowedItems <= 0 {
		return errors.New("xiaohongshu crawl: timing and limit options must be positive")
	}
	if o.DefaultMaxItems > o.MaxAllowedItems {
		return errors.New("xiaohongshu crawl: default_max_items must not exceed max_allowed_items")
	}
	return nil
}

// CrawlWorkflow reads the logged-in creator's profile and note manager.
type CrawlWorkflow struct {
	opts Options
}

// New returns the crawl workflow with default production settings.
func New() *CrawlWorkflow {
	return &CrawlWorkflow{opts: DefaultOptions()}
}

// NewWithOptions validates and builds the workflow from explicit configuration.
func NewWithOptions(opts Options) (*CrawlWorkflow, error) {
	opts = opts.withDefaults()
	if err := opts.validate(); err != nil {
		return nil, err
	}
	return &CrawlWorkflow{opts: opts}, nil
}

// Name identifies the workflow.
func (w *CrawlWorkflow) Name() string { return "xiaohongshu.notes.crawl" }

// Version identifies the workflow revision.
func (w *CrawlWorkflow) Version() string { return "0.1.0" }

// Description explains what the workflow does.
func (w *CrawlWorkflow) Description() string {
	return "读取已登录小红书创作服务平台的账号资料与已发布笔记列表"
}

// Maturity marks this workflow as experimental.
func (w *CrawlWorkflow) Maturity() rpaflow.Maturity { return rpaflow.MaturityExperimental }

// Risk declares required capabilities.
func (w *CrawlWorkflow) Risk() rpaflow.Risk {
	return rpaflow.Risk{
		Level:        rpaflow.RiskMedium,
		Capabilities: []string{"web", "crawl", "human"},
		Description:  "只读读取小红书创作者账号资料和笔记管理列表；不修改内容",
	}
}

// InputSchema returns the JSON Schema for workflow input.
func (w *CrawlWorkflow) InputSchema() json.RawMessage { return inputSchema }

// Run implements the RPA workflow contract.
func (w *CrawlWorkflow) Run(
	ctx context.Context,
	env rpaflow.Environment,
	raw json.RawMessage,
) (rpaflow.Result, error) {
	var input Input
	if err := json.Unmarshal(raw, &input); err != nil {
		return failed(errors.New("invalid input"))
	}
	input.AccountID = strings.TrimSpace(input.AccountID)
	if input.AccountID == "" {
		return failed(errors.New("account_id is required"))
	}
	maxItems := input.MaxItems
	if maxItems == 0 {
		maxItems = w.opts.DefaultMaxItems
	}
	if maxItems < 1 || maxItems > w.opts.MaxAllowedItems {
		return failed(fmt.Errorf("max_items must be between 1 and %d", w.opts.MaxAllowedItems))
	}
	operationTimeout := w.opts.UITimeout + w.opts.LoginWait +
		w.opts.ScrollWait*time.Duration(w.opts.MaxScrolls) + time.Minute
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	session, err := env.Open(ctx, w.opts.ChannelName, channel.OpenOptions{AccountID: input.AccountID})
	if err != nil {
		return failed(fmt.Errorf("open %s channel: %w", w.opts.ChannelName, err))
	}
	defer func() { _ = session.Close() }()

	page := platform.NewPage(session)
	pending, err := platform.EnsureLoggedIn(ctx, env, page, platform.LoginOptions{
		HomeURL:      w.opts.HomeURL,
		LoginURL:     w.opts.LoginURL,
		UITimeout:    w.opts.UITimeout,
		LoginWait:    w.opts.LoginWait,
		PollInterval: w.opts.PollInterval,
		CheckLogin:   platform.LoginPath(),
	})
	if err != nil {
		return failed(err)
	}
	if pending != nil {
		return rpaflow.Result{Status: rpaflow.StatusNeedsHuman, Human: pending}, nil
	}
	_ = page.PersistCookies(ctx, []string{"https://creator.xiaohongshu.com"}, w.opts.CookiePersistTTL)

	profile, err := w.readProfile(ctx, page)
	if err != nil {
		return failed(fmt.Errorf("read profile: %w", err))
	}
	notes, totalCount, err := w.listNotes(ctx, page, maxItems)
	if err != nil {
		return failed(fmt.Errorf("read notes: %w", err))
	}
	if totalCount > 0 {
		profile.NoteCount = totalCount
	}

	output := Output{
		SourceURL:    w.opts.NotesURL,
		CapturedAt:   time.Now().UTC(),
		Profile:      profile,
		VisibleCount: len(notes),
		TotalCount:   totalCount,
		Truncated:    len(notes) < totalCount,
		Items:        notes,
	}
	if len(output.Items) > maxItems {
		output.Items = output.Items[:maxItems]
	}
	data, err := json.Marshal(output)
	if err != nil {
		return failed(fmt.Errorf("encode output: %w", err))
	}
	return rpaflow.Result{Status: rpaflow.StatusSucceeded, Output: data}, nil
}

func (w *CrawlWorkflow) readProfile(ctx context.Context, page *platform.Page) (*Profile, error) {
	script := fmt.Sprintf(`(() => {
		const nameEl = document.querySelector(%q);
		if (!nameEl) return null;
		const descEls = [...document.querySelectorAll(%q)];
		const descEl = descEls.find((el) => (el.innerText || '').includes('小红书账号')) || descEls[0] || null;
		const desc = descEl ? (descEl.innerText || '') : '';
		const xhsMatch = desc.match(/小红书账号[:：]\s*([^\s]+)/);
		let bio = desc.replace(/小红书账号[:：]\s*[^\s]+/g, '').trim();
		if (bio === '还没有简介') bio = '';
		const stats = [...document.querySelectorAll(%q)].map((el) => {
			const numEl = el.querySelector('.numerical');
			return {
				label: (el.innerText || '').replace(numEl ? (numEl.innerText || '') : '', '').trim(),
				value: numEl ? (numEl.innerText || '').trim() : ''
			};
		});
		return {
			name: (nameEl.innerText || '').trim(),
			xhs_id: xhsMatch ? xhsMatch[1] : '',
			bio: bio,
			stats: stats
		};
	})()`, w.opts.ProfileNameSelector, w.opts.ProfileDescSelector, w.opts.ProfileStatSelector)

	deadline := time.Now().Add(w.opts.UITimeout)
	for {
		raw, err := page.Eval(ctx, script)
		if err == nil && raw != nil {
			encoded, encodeErr := json.Marshal(raw)
			if encodeErr != nil {
				return nil, encodeErr
			}
			var parsed struct {
				Name  string `json:"name"`
				XHSID string `json:"xhs_id"`
				Bio   string `json:"bio"`
				Stats []struct {
					Label string `json:"label"`
					Value string `json:"value"`
				} `json:"stats"`
			}
			if decodeErr := json.Unmarshal(encoded, &parsed); decodeErr != nil {
				return nil, decodeErr
			}
			labels := make(map[string]bool)
			for _, stat := range parsed.Stats {
				labels[stat.Label] = true
			}
			if parsed.Name != "" && labels["关注数"] && labels["粉丝数"] && labels["获赞与收藏"] {
				profile := &Profile{Name: parsed.Name, XHSID: parsed.XHSID, Bio: parsed.Bio}
				for _, stat := range parsed.Stats {
					value := parseCount(stat.Value)
					switch stat.Label {
					case "关注数":
						profile.Following = value
					case "粉丝数":
						profile.Followers = value
					case "获赞与收藏":
						profile.LikesAndFavorites = value
					}
				}
				return profile, nil
			}
		}
		if time.Now().After(deadline) {
			return nil, errors.New("profile was not found")
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func (w *CrawlWorkflow) listNotes(
	ctx context.Context,
	page *platform.Page,
	maxItems int,
) ([]Note, int, error) {
	if err := page.Navigate(ctx, w.opts.NotesURL); err != nil {
		return nil, 0, fmt.Errorf("open note manager: %w", err)
	}

	var collected []Note
	seen := make(map[string]bool)
	totalCount := 0
	stagnant := 0
	if err := w.waitForNotes(ctx, page); err != nil {
		return nil, 0, err
	}
	for scroll := 0; scroll <= w.opts.MaxScrolls; scroll++ {
		raw, err := page.Eval(ctx, w.readNotesScript())
		if err != nil {
			return nil, 0, err
		}
		encoded, err := json.Marshal(raw)
		if err != nil {
			return nil, 0, err
		}
		var pageData struct {
			Total int `json:"total"`
			Notes []struct {
				PlatformID string   `json:"platform_id"`
				Title      string   `json:"title"`
				Time       string   `json:"time"`
				CoverURL   string   `json:"cover_url"`
				Type       string   `json:"type"`
				Stats      []string `json:"stats"`
			} `json:"notes"`
		}
		if err := json.Unmarshal(encoded, &pageData); err != nil {
			return nil, 0, err
		}
		if pageData.Total > totalCount {
			totalCount = pageData.Total
		}
		before := len(collected)
		for _, item := range pageData.Notes {
			if item.PlatformID == "" || seen[item.PlatformID] {
				continue
			}
			seen[item.PlatformID] = true
			collected = append(collected, Note{
				PlatformID:  item.PlatformID,
				Title:       item.Title,
				Type:        item.Type,
				PublishedAt: normalizeNoteTime(item.Time),
				CoverURL:    item.CoverURL,
				Metrics:     w.parseNoteStats(item.Stats),
				URL:         w.opts.NoteURLBase + item.PlatformID,
			})
			if len(collected) >= maxItems {
				break
			}
		}
		if len(collected) >= maxItems || (totalCount > 0 && len(collected) >= totalCount) {
			break
		}
		if len(collected) == before {
			stagnant++
			if stagnant >= 2 {
				break
			}
		} else {
			stagnant = 0
		}
		if err := w.scrollNotes(ctx, page); err != nil {
			return nil, 0, err
		}
	}
	return collected, totalCount, nil
}

func (w *CrawlWorkflow) waitForNotes(ctx context.Context, page *platform.Page) error {
	script := fmt.Sprintf(`(() => {
		if (document.querySelectorAll(%q).length > 0) return true;
		const totalEl = [...document.querySelectorAll('*')]
			.find((el) => el.children.length === 0 && /^全部\s*\d+/.test((el.textContent || '').trim()));
		return !!totalEl;
	})()`, w.opts.NoteCardSelector)
	deadline := time.Now().Add(w.opts.UITimeout)
	for {
		raw, err := page.Eval(ctx, script)
		if err == nil {
			if ready, ok := raw.(bool); ok && ready {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return errors.New("note manager did not load")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func (w *CrawlWorkflow) readNotesScript() string {
	return fmt.Sprintf(`(() => {
		const totalEl = [...document.querySelectorAll('*')]
			.find((el) => el.children.length === 0 && /^全部\s*\d+/.test((el.textContent || '').trim()));
		const totalMatch = totalEl ? (totalEl.textContent || '').match(/\d+/) : null;
		const notes = [...document.querySelectorAll(%q)].map((el) => {
			let noteId = '';
			try {
				const info = JSON.parse(el.getAttribute('data-impression') || '{}');
				noteId = info?.noteTarget?.value?.noteId || '';
			} catch (e) {}
			const titleEl = el.querySelector(%q);
			const timeEl = el.querySelector(%q);
			const imgEl = el.querySelector(%q);
			const stats = [...el.querySelectorAll(%q)].map((s) => (s.innerText || '').trim());
			const isVideo = !!el.querySelector(%q);
			return {
				platform_id: noteId,
				title: titleEl ? (titleEl.innerText || titleEl.textContent || '').trim() : '',
				time: timeEl ? (timeEl.innerText || '').trim() : '',
				cover_url: imgEl ? imgEl.src : '',
				type: isVideo ? 'video' : 'image',
				stats: stats
			};
		});
		return {total: totalMatch ? Number(totalMatch[0]) : 0, notes: notes};
	})()`, w.opts.NoteCardSelector, w.opts.NoteTitleSelector, w.opts.NoteTimeSelector,
		w.opts.NoteCoverSelector, w.opts.NoteStatSelector, w.opts.NotePlaySelector)
}

func (w *CrawlWorkflow) scrollNotes(ctx context.Context, page *platform.Page) error {
	script := fmt.Sprintf(`(() => {
		const el = document.querySelector(%q);
		if (!el) return false;
		el.scrollTop = el.scrollHeight;
		return true;
	})()`, w.opts.NoteListScroller)
	if _, err := page.Eval(ctx, script); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(w.opts.ScrollWait):
		return nil
	}
}

var metricKeys = []string{"views", "comments", "likes", "favorites", "shares"}

func (w *CrawlWorkflow) parseNoteStats(stats []string) map[string]string {
	metrics := make(map[string]string, len(metricKeys))
	for i, key := range metricKeys {
		if i < len(stats) {
			metrics[key] = stats[i]
		}
	}
	return metrics
}

func normalizeNoteTime(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.FixedZone("CST", 8*60*60)
	}
	if parsed, err := time.ParseInLocation("2006-01-02 15:04", value, loc); err == nil {
		return parsed.Format(time.RFC3339)
	}
	return value
}

func parseCount(value string) int {
	value = strings.TrimSpace(strings.ReplaceAll(value, ",", ""))
	if value == "" {
		return 0
	}
	multiplier := 1.0
	if strings.HasSuffix(value, "万") {
		multiplier = 10000
		value = strings.TrimSuffix(value, "万")
	} else if strings.HasSuffix(value, "亿") {
		multiplier = 100000000
		value = strings.TrimSuffix(value, "亿")
	}
	number, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0
	}
	return int(number * multiplier)
}

func failed(err error) (rpaflow.Result, error) {
	return rpaflow.Result{Status: rpaflow.StatusFailed}, err
}
