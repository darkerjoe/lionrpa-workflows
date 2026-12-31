// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: xiaohongshu/notes/comments/workflow
// +----------------------------------------------------------------------
package comments

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/darkerjoe/lionrpa-workflows/xiaohongshu/internal/platform"
	"github.com/darkerjoe/lionrpa/channel"
	"github.com/darkerjoe/lionrpa/human"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

const (
	defaultChannelName         = "web"
	defaultTitleSelector       = "#detail-title"
	defaultDescriptionSelector = "#detail-desc"
	defaultCommentsSelector    = ".comments-el"
	defaultParentSelector      = ".parent-comment"
	defaultCommentSelector     = ".comment-item"
	defaultSubCommentSelector  = ".comment-item-sub"
	defaultAuthorSelector      = ".author .name"
	defaultAuthorIDSelector    = ".author a[data-user-id]"
	defaultContentSelector     = ".content .note-text"
	defaultLikesSelector       = ".info .like .like-wrapper .count"
	defaultDateSelector        = ".info .date"
	defaultLocationSelector    = ".info .date .location"
	defaultAuthorTagSelector   = ".author .xhs-tag-author"
	defaultShowMoreSelector    = ".show-more"
	defaultScrollContainer     = ".note-container"
	defaultMaxComments         = 50
	defaultMaxAllowedComments  = 500
	defaultShowMoreRounds      = 20
	defaultMaxScrolls          = 20
)

// Options configures public Xiaohongshu comment collection.
type Options struct {
	ChannelName         string
	TitleSelector       string
	DescriptionSelector string
	CommentsSelector    string
	ParentSelector      string
	CommentSelector     string
	SubCommentSelector  string
	AuthorSelector      string
	AuthorIDSelector    string
	ContentSelector     string
	LikesSelector       string
	DateSelector        string
	LocationSelector    string
	AuthorTagSelector   string
	ShowMoreSelector    string
	ScrollContainer     string
	UITimeout           time.Duration
	PollInterval        time.Duration
	ScrollWait          time.Duration
	ShowMoreRounds      int
	MaxScrolls          int
	CookiePersistTTL    time.Duration
	DefaultMaxComments  int
	MaxAllowedComments  int
}

// DefaultOptions returns production defaults for the current XHS note DOM.
func DefaultOptions() Options {
	return Options{
		ChannelName:         defaultChannelName,
		TitleSelector:       defaultTitleSelector,
		DescriptionSelector: defaultDescriptionSelector,
		CommentsSelector:    defaultCommentsSelector,
		ParentSelector:      defaultParentSelector,
		CommentSelector:     defaultCommentSelector,
		SubCommentSelector:  defaultSubCommentSelector,
		AuthorSelector:      defaultAuthorSelector,
		AuthorIDSelector:    defaultAuthorIDSelector,
		ContentSelector:     defaultContentSelector,
		LikesSelector:       defaultLikesSelector,
		DateSelector:        defaultDateSelector,
		LocationSelector:    defaultLocationSelector,
		AuthorTagSelector:   defaultAuthorTagSelector,
		ShowMoreSelector:    defaultShowMoreSelector,
		ScrollContainer:     defaultScrollContainer,
		UITimeout:           60 * time.Second,
		PollInterval:        time.Second,
		ScrollWait:          2 * time.Second,
		ShowMoreRounds:      defaultShowMoreRounds,
		MaxScrolls:          defaultMaxScrolls,
		CookiePersistTTL:    168 * time.Hour,
		DefaultMaxComments:  defaultMaxComments,
		MaxAllowedComments:  defaultMaxAllowedComments,
	}
}

func (o Options) withDefaults() Options {
	d := DefaultOptions()
	if o.ChannelName == "" {
		o.ChannelName = d.ChannelName
	}
	if o.TitleSelector == "" {
		o.TitleSelector = d.TitleSelector
	}
	if o.DescriptionSelector == "" {
		o.DescriptionSelector = d.DescriptionSelector
	}
	if o.CommentsSelector == "" {
		o.CommentsSelector = d.CommentsSelector
	}
	if o.ParentSelector == "" {
		o.ParentSelector = d.ParentSelector
	}
	if o.CommentSelector == "" {
		o.CommentSelector = d.CommentSelector
	}
	if o.SubCommentSelector == "" {
		o.SubCommentSelector = d.SubCommentSelector
	}
	if o.AuthorSelector == "" {
		o.AuthorSelector = d.AuthorSelector
	}
	if o.AuthorIDSelector == "" {
		o.AuthorIDSelector = d.AuthorIDSelector
	}
	if o.ContentSelector == "" {
		o.ContentSelector = d.ContentSelector
	}
	if o.LikesSelector == "" {
		o.LikesSelector = d.LikesSelector
	}
	if o.DateSelector == "" {
		o.DateSelector = d.DateSelector
	}
	if o.LocationSelector == "" {
		o.LocationSelector = d.LocationSelector
	}
	if o.AuthorTagSelector == "" {
		o.AuthorTagSelector = d.AuthorTagSelector
	}
	if o.ShowMoreSelector == "" {
		o.ShowMoreSelector = d.ShowMoreSelector
	}
	if o.ScrollContainer == "" {
		o.ScrollContainer = d.ScrollContainer
	}
	if o.MaxScrolls <= 0 {
		o.MaxScrolls = d.MaxScrolls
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
	if o.ShowMoreRounds <= 0 {
		o.ShowMoreRounds = d.ShowMoreRounds
	}
	if o.CookiePersistTTL <= 0 {
		o.CookiePersistTTL = d.CookiePersistTTL
	}
	if o.DefaultMaxComments == 0 {
		o.DefaultMaxComments = d.DefaultMaxComments
	}
	if o.MaxAllowedComments == 0 {
		o.MaxAllowedComments = d.MaxAllowedComments
	}
	return o
}

func (o Options) validate() error {
	if o.ChannelName == "" || o.TitleSelector == "" || o.DescriptionSelector == "" || o.CommentsSelector == "" ||
		o.ParentSelector == "" || o.CommentSelector == "" || o.SubCommentSelector == "" ||
		o.AuthorSelector == "" || o.AuthorIDSelector == "" || o.ContentSelector == "" ||
		o.LikesSelector == "" || o.DateSelector == "" || o.LocationSelector == "" ||
		o.AuthorTagSelector == "" || o.ShowMoreSelector == "" || o.ScrollContainer == "" {
		return errors.New("xiaohongshu comments: selector options must not be empty")
	}
	if o.UITimeout <= 0 || o.PollInterval <= 0 || o.ScrollWait <= 0 || o.ShowMoreRounds <= 0 || o.MaxScrolls <= 0 ||
		o.CookiePersistTTL <= 0 || o.DefaultMaxComments <= 0 || o.MaxAllowedComments <= 0 {
		return errors.New("xiaohongshu comments: timing and limit options must be positive")
	}
	if o.DefaultMaxComments > o.MaxAllowedComments {
		return errors.New("xiaohongshu comments: default_max_comments must not exceed max_allowed_comments")
	}
	return nil
}

// CommentsWorkflow reads one public note's comments.
type CommentsWorkflow struct {
	opts Options
}

// New returns the comments workflow with current production defaults.
func New() *CommentsWorkflow {
	return &CommentsWorkflow{opts: DefaultOptions()}
}

// NewWithOptions validates and builds a comments workflow.
func NewWithOptions(opts Options) (*CommentsWorkflow, error) {
	opts = opts.withDefaults()
	if err := opts.validate(); err != nil {
		return nil, err
	}
	return &CommentsWorkflow{opts: opts}, nil
}

// Name identifies the workflow.
func (w *CommentsWorkflow) Name() string { return "xiaohongshu.notes.comments" }

// Version identifies the workflow revision.
func (w *CommentsWorkflow) Version() string { return "0.2.0" }

// Description explains what the workflow does.
func (w *CommentsWorkflow) Description() string {
	return "读取小红书公开笔记的评论正文和回复"
}

// Maturity marks this workflow as experimental.
func (w *CommentsWorkflow) Maturity() rpaflow.Maturity { return rpaflow.MaturityExperimental }

// Risk declares required capabilities.
func (w *CommentsWorkflow) Risk() rpaflow.Risk {
	return rpaflow.Risk{
		Level:        rpaflow.RiskMedium,
		Capabilities: []string{"web", "read"},
		Description:  "读取公开笔记评论；不写入平台",
	}
}

// InputSchema returns the JSON Schema.
func (w *CommentsWorkflow) InputSchema() json.RawMessage { return inputSchema }

// Run implements the workflow contract.
func (w *CommentsWorkflow) Run(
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
	operationTimeout := w.opts.UITimeout +
		w.opts.ScrollWait*time.Duration(w.opts.ShowMoreRounds+w.opts.MaxScrolls*2) + time.Minute
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	session, err := env.Open(ctx, w.opts.ChannelName, channel.OpenOptions{AccountID: input.AccountID})
	if err != nil {
		return failed(fmt.Errorf("open %s channel: %w", w.opts.ChannelName, err))
	}
	defer func() { _ = session.Close() }()
	page := platform.NewPage(session)
	_ = page.PersistCookies(ctx, []string{"https://www.xiaohongshu.com"}, w.opts.CookiePersistTTL)
	if err := page.Navigate(ctx, input.URL); err != nil {
		return failed(fmt.Errorf("open note page: %w", err))
	}
	loginWall, err := w.waitForNote(ctx, page)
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
	for round := 0; round < 2; round++ {
		if err := w.loadComments(ctx, page); err != nil {
			return failed(err)
		}
		if err := w.expandReplies(ctx, page); err != nil {
			return failed(err)
		}
	}
	rawNote, err := w.readNote(ctx, page)
	if err != nil {
		return failed(err)
	}
	var note struct {
		Title        string    `json:"title"`
		Description  string    `json:"description"`
		CommentCount *int      `json:"comment_count"`
		Comments     []Comment `json:"comments"`
		Total        int       `json:"total"`
	}
	if err := decodeResult(rawNote, &note); err != nil {
		return failed(err)
	}
	captured := countComments(note.Comments)
	trimmed := trimComments(note.Comments, input.MaxComments)
	trimmedCount := countComments(trimmed)
	if trimmed == nil {
		trimmed = []Comment{}
	}
	truncated := note.Total > trimmedCount ||
		(note.CommentCount != nil && *note.CommentCount > trimmedCount) ||
		trimmedCount < captured
	output := Output{
		NoteID:        noteID(input.URL),
		SourceURL:     page.URL(ctx),
		Title:         note.Title,
		Description:   note.Description,
		CommentCount:  note.CommentCount,
		CapturedCount: trimmedCount,
		Truncated:     truncated,
		CapturedAt:    time.Now().UTC(),
		Comments:      trimmed,
	}
	if output.NoteID == "" {
		output.NoteID = noteIDFromURL(output.SourceURL)
	}
	data, err := json.Marshal(output)
	if err != nil {
		return rpaflow.Result{}, err
	}
	return rpaflow.Result{Status: rpaflow.StatusSucceeded, Output: data}, nil
}

func (w *CommentsWorkflow) prepareInput(input *Input) error {
	input.AccountID = strings.TrimSpace(input.AccountID)
	input.URL = strings.TrimSpace(input.URL)
	if input.AccountID == "" {
		return errors.New("account_id is required")
	}
	if input.URL == "" {
		return errors.New("url is required")
	}
	parsed, err := url.Parse(input.URL)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return errors.New("url must be an http(s) URL")
	}
	host := strings.ToLower(parsed.Hostname())
	if host != "xiaohongshu.com" && !strings.HasSuffix(host, ".xiaohongshu.com") {
		return errors.New("url must be a xiaohongshu.com URL")
	}
	if input.MaxComments <= 0 {
		input.MaxComments = w.opts.DefaultMaxComments
	}
	if input.MaxComments > w.opts.MaxAllowedComments {
		return fmt.Errorf("max_comments must be at most %d", w.opts.MaxAllowedComments)
	}
	return nil
}

func (w *CommentsWorkflow) waitForNote(ctx context.Context, page *platform.Page) (bool, error) {
	script := fmt.Sprintf(`(() => {
		const login = !!document.querySelector('.login-container, .login-modal, .login-modal-wrapper') ||
			location.pathname === '/login';
		const title = !!document.querySelector(%q);
		const root = document.querySelector(%q);
		const parentCount = document.querySelectorAll(%q).length;
		const rootText = root ? (root.innerText || '') : '';
		const zero = /共\s*0\s*条评论/.test(rootText);
		const text = document.body ? (document.body.innerText || '') : '';
		const comments = !!root && (parentCount > 0 || zero || /暂无评论|还没有评论/.test(text));
		return {login, title, comments, empty: /暂无评论|还没有评论/.test(text)};
	})()`, w.opts.TitleSelector, w.opts.CommentsSelector, w.opts.ParentSelector)
	deadline := time.Now().Add(w.opts.UITimeout)
	for {
		raw, err := page.Eval(ctx, script)
		if err == nil {
			var state struct {
				Login    bool `json:"login"`
				Title    bool `json:"title"`
				Comments bool `json:"comments"`
				Empty    bool `json:"empty"`
			}
			if decodeErr := decodeResult(raw, &state); decodeErr == nil {
				if state.Login {
					return true, nil
				}
				if state.Comments || (state.Title && state.Empty) {
					return false, nil
				}
			}
		}
		if time.Now().After(deadline) {
			return false, errors.New("note comments did not appear in time")
		}
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func (w *CommentsWorkflow) loadComments(ctx context.Context, page *platform.Page) error {
	scrollScript := fmt.Sprintf(`(() => {
		const scroller = document.querySelector(%q) || document.scrollingElement;
		if (!scroller) return -1;
		scroller.scrollTop = scroller.scrollHeight;
		return document.querySelectorAll(%q).length;
	})()`, w.opts.ScrollContainer, w.opts.ParentSelector)
	countScript := fmt.Sprintf(`document.querySelectorAll(%q).length`, w.opts.ParentSelector)
	previous := -1
	stable := 0
	for i := 0; i < w.opts.MaxScrolls; i++ {
		_, err := page.Eval(ctx, scrollScript)
		if err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.ScrollWait):
		}
		raw, err := page.Eval(ctx, countScript)
		if err != nil {
			return err
		}
		count, _ := raw.(float64)
		if int(count) <= previous {
			stable++
			if stable >= 2 {
				return nil
			}
			continue
		}
		stable = 0
		previous = int(count)
	}
	return nil
}

func (w *CommentsWorkflow) expandReplies(ctx context.Context, page *platform.Page) error {
	script := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const buttons = [...document.querySelectorAll(%q)].filter(visible);
		buttons.forEach((el) => el.click());
		return buttons.length;
	})()`, w.opts.ShowMoreSelector)
	for i := 0; i < w.opts.ShowMoreRounds; i++ {
		raw, err := page.Eval(ctx, script)
		if err != nil {
			return err
		}
		if clicked, _ := raw.(float64); clicked == 0 {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
	return nil
}

func (w *CommentsWorkflow) readNote(ctx context.Context, page *platform.Page) (any, error) {
	script := fmt.Sprintf(`(() => {
		const text = (el) => (el?.innerText || '').trim();
		const parse = (el) => {
			const authorLink = el.querySelector(%q);
			const author = text(el.querySelector(%q));
			const authorID = el.querySelector(%q)?.getAttribute('data-user-id') || '';
			const id = (el.id || '').replace(/^comment-/, '');
			const likes = text(el.querySelector(%q));
			const dateEl = el.querySelector(%q);
			const date = dateEl ? text(dateEl.querySelector('span:not(.location)')) || text(dateEl) : '';
			const location = text(el.querySelector(%q));
			const content = text(el.querySelector(%q));
			let authorT = author;
			return {
				comment_id: id,
				author: authorT,
				author_id: authorID,
				content: content,
				likes: likes,
				date_text: date,
				location: location,
				is_author: !!el.querySelector(%q),
				replies: []
			};
		};
		const parentWrappers = [...document.querySelectorAll(%q)];
		const result = [];
		for (const wrapper of parentWrappers) {
			const parent = wrapper.querySelector(%q + ':not(' + %q + ')');
			if (!parent) continue;
			const item = parse(parent);
			const replies = [...wrapper.querySelectorAll('.reply-container ' + %q)].map(parse);
			item.replies = replies;
			result.push(item);
		}
		const commentsEl = document.querySelector(%q);
		let commentCount = null;
		if (commentsEl) {
			const match = (commentsEl.innerText || '').match(/共\s*(\d+)\s*条评论/);
			if (match) commentCount = Number(match[1]);
		}
		return {
			title: text(document.querySelector(%q)),
			description: text(document.querySelector(%q)),
			comment_count: commentCount,
			comments: result,
			total: result.reduce((n, c) => n + 1 + (c.replies || []).length, 0)
		};
	})()`, w.opts.AuthorIDSelector, w.opts.AuthorSelector, w.opts.AuthorIDSelector,
		w.opts.LikesSelector, w.opts.DateSelector, w.opts.LocationSelector, w.opts.ContentSelector,
		w.opts.AuthorTagSelector, w.opts.ParentSelector, w.opts.CommentSelector,
		w.opts.SubCommentSelector, w.opts.SubCommentSelector, w.opts.CommentsSelector,
		w.opts.TitleSelector, w.opts.DescriptionSelector)
	raw, err := page.Eval(ctx, script)
	if err != nil {
		return nil, err
	}
	return raw, nil
}

func loginRequest(ctx context.Context, page *platform.Page) (*human.Request, error) {
	screenshot, err := page.Screenshot(ctx)
	if err != nil {
		return &human.Request{Kind: human.KindOther, Prompt: "请登录小红书后重试评论采集。"}, nil
	}
	data, _ := json.Marshal(platform.LoginRequestData{
		URL:         page.URL(ctx),
		ImageBase64: base64.StdEncoding.EncodeToString(screenshot),
		MediaType:   "image/png",
	})
	return &human.Request{Kind: human.KindOther, Prompt: "请登录小红书后重试评论采集。", Data: data}, nil
}

func countComments(comments []Comment) int {
	total := 0
	for _, comment := range comments {
		total++
		total += len(comment.Replies)
	}
	return total
}

func trimComments(comments []Comment, max int) []Comment {
	if max <= 0 {
		return comments
	}
	result := make([]Comment, 0, len(comments))
	remaining := max
	for _, comment := range comments {
		if remaining <= 0 {
			break
		}
		item := comment
		item.Replies = append([]Comment(nil), comment.Replies...)
		remaining--
		if remaining > 0 && len(item.Replies) > 0 {
			if len(item.Replies) > remaining {
				item.Replies = item.Replies[:remaining]
			}
			remaining -= len(item.Replies)
		} else {
			item.Replies = nil
		}
		result = append(result, item)
	}
	return result
}

var noteIDPattern = regexp.MustCompile(`/(?:explore|discovery/item)/([^/?#]+)`)

func noteID(rawURL string) string {
	return noteIDFromURL(rawURL)
}

func noteIDFromURL(rawURL string) string {
	match := noteIDPattern.FindStringSubmatch(rawURL)
	if len(match) < 2 {
		return ""
	}
	return match[1]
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
