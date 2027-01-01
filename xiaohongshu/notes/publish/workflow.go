// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: xiaohongshu/notes/publish/workflow
// +----------------------------------------------------------------------
package publish

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/darkerjoe/lionrpa-workflows/xiaohongshu/internal/platform"
	"github.com/darkerjoe/lionrpa/channel"
	"github.com/darkerjoe/lionrpa/human"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

const (
	defaultChannelName           = "web"
	defaultHomeURL               = "https://creator.xiaohongshu.com/new/home"
	defaultPublishURL            = "https://creator.xiaohongshu.com/publish/publish?from=menu&target=video"
	defaultImagePublishURL       = "https://creator.xiaohongshu.com/publish/publish?from=menu&target=image"
	defaultNotesURL              = "https://creator.xiaohongshu.com/new/note-manager"
	defaultLoginURL              = "https://creator.xiaohongshu.com/login"
	defaultVideoInput            = "input[type=file]"
	defaultImageInput            = "input[type=file]"
	defaultMaxImages             = 18
	defaultTitleSelector         = `input[placeholder*="填写标题"], [contenteditable="true"][data-placeholder*="标题"]`
	defaultBodySelector          = `div.tiptap.ProseMirror[contenteditable="true"]`
	defaultPublishButtonText     = "发布"
	defaultGuideDismissText      = "我知道了"
	defaultVisibilityControl     = ".d-select-content"
	defaultVisibilityOption      = ".custom-option"
	defaultVisibilityUserSearch  = `input[placeholder="搜索用户"]`
	defaultVisibilityUserModal   = ".select-user-modal"
	defaultVisibilityUserItem    = ".user-item"
	defaultVisibilityUserConfirm = "确定"
	defaultScheduleSwitchText    = "定时发布"
	defaultScheduleInput         = ".d-datepicker-input-filter input"
	defaultCoverEditSelector     = ".cover-edit-entry"
	defaultCoverInput            = `input.upload-input[accept*="image"]`
	defaultCoverDoneText         = "完成"
	defaultCoverModalSelector    = ".cover-modal"
	defaultImageEditSelector     = ".edit-btn"
	defaultImageEditorSelector   = ".image-mojito-modal"
	defaultCropTabText           = "裁剪"
	defaultCropRatioSelector     = ".ratio-option"
	defaultNoteCardSelector      = ".note-card"
	defaultNoteTitleSelector     = ".note-card__title"
	defaultNoteURLBase           = "https://www.xiaohongshu.com/explore/"
	defaultMaxTitleRunes         = 20
)

// Options configures Xiaohongshu video/image note publishing.
type Options struct {
	ChannelName           string
	HomeURL               string
	PublishURL            string
	ImagePublishURL       string
	NotesURL              string
	LoginURL              string
	VideoInput            string
	ImageInput            string
	MaxImages             int
	TitleSelector         string
	BodySelector          string
	PublishButtonText     string
	GuideDismissText      string
	VisibilityControl     string
	VisibilityOption      string
	VisibilityUserSearch  string
	VisibilityUserModal   string
	VisibilityUserItem    string
	VisibilityUserConfirm string
	ScheduleSwitchText    string
	ScheduleInput         string
	CoverEditSelector     string
	CoverInput            string
	CoverDoneText         string
	CoverModalSelector    string
	ImageEditSelector     string
	ImageEditorSelector   string
	CropTabText           string
	CropRatioSelector     string
	NoteCardSelector      string
	NoteTitleSelector     string
	NoteURLBase           string
	UITimeout             time.Duration
	UploadTimeout         time.Duration
	LoginWait             time.Duration
	BackfillTimeout       time.Duration
	PollInterval          time.Duration
	CookiePersistTTL      time.Duration
}

// DefaultOptions returns current creator-platform defaults.
func DefaultOptions() Options {
	return Options{
		ChannelName:           defaultChannelName,
		HomeURL:               defaultHomeURL,
		PublishURL:            defaultPublishURL,
		ImagePublishURL:       defaultImagePublishURL,
		NotesURL:              defaultNotesURL,
		LoginURL:              defaultLoginURL,
		VideoInput:            defaultVideoInput,
		ImageInput:            defaultImageInput,
		MaxImages:             defaultMaxImages,
		TitleSelector:         defaultTitleSelector,
		BodySelector:          defaultBodySelector,
		PublishButtonText:     defaultPublishButtonText,
		GuideDismissText:      defaultGuideDismissText,
		VisibilityControl:     defaultVisibilityControl,
		VisibilityOption:      defaultVisibilityOption,
		VisibilityUserSearch:  defaultVisibilityUserSearch,
		VisibilityUserModal:   defaultVisibilityUserModal,
		VisibilityUserItem:    defaultVisibilityUserItem,
		VisibilityUserConfirm: defaultVisibilityUserConfirm,
		ScheduleSwitchText:    defaultScheduleSwitchText,
		ScheduleInput:         defaultScheduleInput,
		CoverEditSelector:     defaultCoverEditSelector,
		CoverInput:            defaultCoverInput,
		CoverDoneText:         defaultCoverDoneText,
		CoverModalSelector:    defaultCoverModalSelector,
		ImageEditSelector:     defaultImageEditSelector,
		ImageEditorSelector:   defaultImageEditorSelector,
		CropTabText:           defaultCropTabText,
		CropRatioSelector:     defaultCropRatioSelector,
		NoteCardSelector:      defaultNoteCardSelector,
		NoteTitleSelector:     defaultNoteTitleSelector,
		NoteURLBase:           defaultNoteURLBase,
		UITimeout:             60 * time.Second,
		UploadTimeout:         5 * time.Minute,
		LoginWait:             2 * time.Minute,
		BackfillTimeout:       30 * time.Second,
		PollInterval:          time.Second,
		CookiePersistTTL:      168 * time.Hour,
	}
}

func (o Options) withDefaults() Options {
	d := DefaultOptions()
	if o.ChannelName == "" {
		o.ChannelName = d.ChannelName
	}
	if o.HomeURL == "" {
		o.HomeURL = d.HomeURL
	}
	if o.PublishURL == "" {
		o.PublishURL = d.PublishURL
	}
	if o.ImagePublishURL == "" {
		o.ImagePublishURL = d.ImagePublishURL
	}
	if o.NotesURL == "" {
		o.NotesURL = d.NotesURL
	}
	if o.LoginURL == "" {
		o.LoginURL = d.LoginURL
	}
	if o.VideoInput == "" {
		o.VideoInput = d.VideoInput
	}
	if o.ImageInput == "" {
		o.ImageInput = d.ImageInput
	}
	if o.MaxImages <= 0 {
		o.MaxImages = d.MaxImages
	}
	if o.TitleSelector == "" {
		o.TitleSelector = d.TitleSelector
	}
	if o.BodySelector == "" {
		o.BodySelector = d.BodySelector
	}
	if o.PublishButtonText == "" {
		o.PublishButtonText = d.PublishButtonText
	}
	if o.GuideDismissText == "" {
		o.GuideDismissText = d.GuideDismissText
	}
	if o.VisibilityControl == "" {
		o.VisibilityControl = d.VisibilityControl
	}
	if o.VisibilityOption == "" {
		o.VisibilityOption = d.VisibilityOption
	}
	if o.VisibilityUserSearch == "" {
		o.VisibilityUserSearch = d.VisibilityUserSearch
	}
	if o.VisibilityUserModal == "" {
		o.VisibilityUserModal = d.VisibilityUserModal
	}
	if o.VisibilityUserItem == "" {
		o.VisibilityUserItem = d.VisibilityUserItem
	}
	if o.VisibilityUserConfirm == "" {
		o.VisibilityUserConfirm = d.VisibilityUserConfirm
	}
	if o.ScheduleSwitchText == "" {
		o.ScheduleSwitchText = d.ScheduleSwitchText
	}
	if o.ScheduleInput == "" {
		o.ScheduleInput = d.ScheduleInput
	}
	if o.CoverEditSelector == "" {
		o.CoverEditSelector = d.CoverEditSelector
	}
	if o.CoverInput == "" {
		o.CoverInput = d.CoverInput
	}
	if o.CoverDoneText == "" {
		o.CoverDoneText = d.CoverDoneText
	}
	if o.CoverModalSelector == "" {
		o.CoverModalSelector = d.CoverModalSelector
	}
	if o.ImageEditSelector == "" {
		o.ImageEditSelector = d.ImageEditSelector
	}
	if o.ImageEditorSelector == "" {
		o.ImageEditorSelector = d.ImageEditorSelector
	}
	if o.CropTabText == "" {
		o.CropTabText = d.CropTabText
	}
	if o.CropRatioSelector == "" {
		o.CropRatioSelector = d.CropRatioSelector
	}
	if o.NoteCardSelector == "" {
		o.NoteCardSelector = d.NoteCardSelector
	}
	if o.NoteTitleSelector == "" {
		o.NoteTitleSelector = d.NoteTitleSelector
	}
	if o.NoteURLBase == "" {
		o.NoteURLBase = d.NoteURLBase
	}
	if o.UITimeout <= 0 {
		o.UITimeout = d.UITimeout
	}
	if o.UploadTimeout <= 0 {
		o.UploadTimeout = d.UploadTimeout
	}
	if o.LoginWait <= 0 {
		o.LoginWait = d.LoginWait
	}
	if o.BackfillTimeout <= 0 {
		o.BackfillTimeout = d.BackfillTimeout
	}
	if o.PollInterval <= 0 {
		o.PollInterval = d.PollInterval
	}
	if o.CookiePersistTTL <= 0 {
		o.CookiePersistTTL = d.CookiePersistTTL
	}
	return o
}

func (o Options) validate() error {
	if o.ChannelName == "" || o.HomeURL == "" || o.PublishURL == "" || o.ImagePublishURL == "" || o.NotesURL == "" || o.LoginURL == "" ||
		o.VideoInput == "" || o.ImageInput == "" || o.MaxImages <= 0 || o.TitleSelector == "" || o.BodySelector == "" || o.PublishButtonText == "" ||
		o.GuideDismissText == "" || o.VisibilityControl == "" || o.VisibilityOption == "" ||
		o.VisibilityUserSearch == "" || o.VisibilityUserModal == "" || o.VisibilityUserItem == "" || o.VisibilityUserConfirm == "" ||
		o.ScheduleSwitchText == "" || o.ScheduleInput == "" ||
		o.CoverEditSelector == "" || o.CoverInput == "" || o.CoverDoneText == "" || o.CoverModalSelector == "" ||
		o.ImageEditSelector == "" || o.ImageEditorSelector == "" || o.CropTabText == "" || o.CropRatioSelector == "" ||
		o.NoteCardSelector == "" || o.NoteTitleSelector == "" || o.NoteURLBase == "" {
		return errors.New("xiaohongshu publish: url and selector options must not be empty")
	}
	if o.UITimeout <= 0 || o.UploadTimeout <= 0 || o.LoginWait <= 0 || o.BackfillTimeout <= 0 ||
		o.PollInterval <= 0 || o.CookiePersistTTL <= 0 {
		return errors.New("xiaohongshu publish: timing options must be positive")
	}
	return nil
}

// PublishWorkflow publishes a local video or image set as a Xiaohongshu note.
type PublishWorkflow struct {
	opts Options
}

// New returns the publish workflow with production defaults.
func New() *PublishWorkflow { return &PublishWorkflow{opts: DefaultOptions()} }

// NewWithOptions validates and builds the workflow from explicit configuration.
func NewWithOptions(opts Options) (*PublishWorkflow, error) {
	opts = opts.withDefaults()
	if err := opts.validate(); err != nil {
		return nil, err
	}
	return &PublishWorkflow{opts: opts}, nil
}

// Name identifies the workflow.
func (w *PublishWorkflow) Name() string { return "xiaohongshu.notes.publish" }

// Version identifies the workflow revision.
func (w *PublishWorkflow) Version() string { return "0.5.0" }

// Description explains the workflow.
func (w *PublishWorkflow) Description() string {
	return "在已登录小红书创作服务平台上传并发布视频或图文笔记"
}

// Maturity marks this workflow as experimental.
func (w *PublishWorkflow) Maturity() rpaflow.Maturity { return rpaflow.MaturityExperimental }

// Risk declares required capabilities.
func (w *PublishWorkflow) Risk() rpaflow.Risk {
	return rpaflow.Risk{
		Level:        rpaflow.RiskHigh,
		Capabilities: []string{"web", "publish", "human"},
		Description:  "真实创建并发布小红书视频或图文笔记；可能触发平台扫码验证",
	}
}

// InputSchema returns the JSON Schema.
func (w *PublishWorkflow) InputSchema() json.RawMessage { return inputSchema }

// Run implements the RPA workflow contract.
func (w *PublishWorkflow) Run(
	ctx context.Context,
	env rpaflow.Environment,
	raw json.RawMessage,
) (rpaflow.Result, error) {
	var input Input
	if err := json.Unmarshal(raw, &input); err != nil {
		return failed(errors.New("invalid input"))
	}
	topics, mediaType, err := prepareInput(&input, w.opts.MaxImages)
	if err != nil {
		return failed(err)
	}
	publishURL := w.opts.PublishURL
	inputSelector := w.opts.VideoInput
	uploadFiles := []string{input.Video}
	if mediaType == "image" {
		publishURL = w.opts.ImagePublishURL
		inputSelector = w.opts.ImageInput
		uploadFiles = input.Images
	}
	operationTimeout := w.opts.UITimeout + w.opts.UploadTimeout + w.opts.LoginWait + w.opts.BackfillTimeout + time.Minute
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	session, err := env.Open(ctx, w.opts.ChannelName, channel.OpenOptions{AccountID: input.AccountID})
	if err != nil {
		return failed(fmt.Errorf("open %s channel: %w", w.opts.ChannelName, err))
	}
	defer func() { _ = session.Close() }()
	page := platform.NewPage(session)
	pending, err := platform.EnsureLoggedIn(ctx, env, page, platform.LoginOptions{
		HomeURL:      publishURL,
		LoginURL:     w.opts.LoginURL,
		UITimeout:    w.opts.UITimeout,
		LoginWait:    w.opts.LoginWait,
		PollInterval: w.opts.PollInterval,
		CheckLogin:   platform.LoginPath(),
	})
	if err != nil {
		return failed(fmt.Errorf("ensure login: %w", err))
	}
	if pending != nil {
		return rpaflow.Result{Status: rpaflow.StatusNeedsHuman, Human: pending}, nil
	}
	_ = page.PersistCookies(ctx, []string{"https://creator.xiaohongshu.com"}, w.opts.CookiePersistTTL)

	if err := page.Navigate(ctx, publishURL); err != nil {
		return failed(fmt.Errorf("open publish page: %w", err))
	}
	if err := w.waitForSelector(ctx, page, inputSelector, w.opts.UITimeout); err != nil {
		return failed(fmt.Errorf("publish form: %w", err))
	}
	if err := page.Upload(ctx, inputSelector, uploadFiles); err != nil {
		return failed(fmt.Errorf("upload %s: %w", mediaType, err))
	}
	if err := w.waitForSelector(ctx, page, w.opts.TitleSelector, w.opts.UploadTimeout); err != nil {
		return failed(fmt.Errorf("wait for title field: %w", err))
	}
	if err := w.fillEditable(ctx, page, w.opts.TitleSelector, input.Title); err != nil {
		return failed(fmt.Errorf("fill title: %w", err))
	}
	body := buildBody(input.Description, topics)
	if strings.TrimSpace(body) == "" {
		body = input.Title
	}
	if err := w.fillEditable(ctx, page, w.opts.BodySelector, body); err != nil {
		return failed(fmt.Errorf("fill body: %w", err))
	}
	// Topic autocomplete can remain open after a body ending in a hashtag and
	// swallow the first click on the options panel.
	_ = page.Press(ctx, w.opts.BodySelector, "Escape")
	if mediaType == "video" {
		switch {
		case input.Cover != "":
			if err := w.setCover(ctx, page, input.Cover, input.CoverCrop); err != nil {
				return failed(fmt.Errorf("set cover: %w", err))
			}
		case input.CoverAI:
			if err := w.setAICover(ctx, page, input.CoverAIIndex); err != nil {
				return failed(fmt.Errorf("set AI cover: %w", err))
			}
		case input.CoverTemplate != "":
			if err := w.setCoverTemplate(ctx, page, "video", input.CoverTemplate, input.CoverTemplateIndex); err != nil {
				return failed(fmt.Errorf("set cover template: %w", err))
			}
		}
	}
	if mediaType == "image" {
		switch {
		case input.CoverAI:
			if err := w.setImageAICover(ctx, page, input.CoverAIIndex); err != nil {
				return failed(fmt.Errorf("set image AI cover: %w", err))
			}
		case input.CoverTemplate != "":
			if err := w.setCoverTemplate(ctx, page, "image", input.CoverTemplate, input.CoverTemplateIndex); err != nil {
				return failed(fmt.Errorf("set image cover template: %w", err))
			}
		case input.CoverCrop != "":
			if err := w.cropImageCover(ctx, page, input.CoverCrop); err != nil {
				return failed(fmt.Errorf("crop image cover: %w", err))
			}
		}
	}
	if err := w.applyPublishOptions(ctx, page, input); err != nil {
		return failed(err)
	}
	if err := w.waitForPublishButton(ctx, page, w.opts.UITimeout); err != nil {
		return failed(err)
	}

	if input.DryRun {
		data, err := json.Marshal(Output{
			Published:          false,
			DryRun:             true,
			FinalURL:           page.URL(ctx),
			Title:              input.Title,
			MediaType:          mediaType,
			Topics:             topics,
			Visibility:         input.Visibility,
			VisibilityUsers:    input.VisibilityUsers,
			VisibilityUserIDs:  input.VisibilityUserIDs,
			ScheduledAt:        input.ScheduledAt,
			Scheduled:          input.ScheduledAt != "",
			CoverUploaded:      input.Cover != "",
			CoverCrop:          input.CoverCrop,
			CoverAI:            input.CoverAI,
			CoverAIIndex:       input.CoverAIIndex,
			CoverTemplate:      input.CoverTemplate,
			CoverTemplateIndex: input.CoverTemplateIndex,
		})
		if err != nil {
			return rpaflow.Result{}, err
		}
		return rpaflow.Result{Status: rpaflow.StatusSucceeded, Output: data}, nil
	}

	if err := w.clickPublish(ctx, page); err != nil {
		return failed(err)
	}
	verification, err := w.waitForPublishResult(ctx, page, w.opts.UITimeout)
	if err != nil {
		return failed(err)
	}
	if verification {
		request, reqErr := w.verificationRequest(ctx, page)
		if reqErr != nil {
			return failed(reqErr)
		}
		return rpaflow.Result{Status: rpaflow.StatusNeedsHuman, Human: request}, nil
	}
	noteID, noteURL, confirmed := w.backfill(ctx, page, input.Title)
	data, err := json.Marshal(Output{
		Published:          true,
		FinalURL:           page.URL(ctx),
		Title:              input.Title,
		MediaType:          mediaType,
		Topics:             topics,
		Visibility:         input.Visibility,
		VisibilityUsers:    input.VisibilityUsers,
		VisibilityUserIDs:  input.VisibilityUserIDs,
		ScheduledAt:        input.ScheduledAt,
		Scheduled:          input.ScheduledAt != "",
		CoverUploaded:      input.Cover != "",
		CoverCrop:          input.CoverCrop,
		CoverAI:            input.CoverAI,
		CoverAIIndex:       input.CoverAIIndex,
		CoverTemplate:      input.CoverTemplate,
		CoverTemplateIndex: input.CoverTemplateIndex,
		PlatformNoteID:     noteID,
		NoteURL:            noteURL,
		BackfillConfirmed:  confirmed,
	})
	if err != nil {
		return rpaflow.Result{}, err
	}
	return rpaflow.Result{Status: rpaflow.StatusSucceeded, Output: data}, nil
}

func (w *PublishWorkflow) setCover(ctx context.Context, page *platform.Page, cover, crop string) error {
	if err := w.waitForSelector(ctx, page, w.opts.CoverEditSelector, w.opts.UITimeout); err != nil {
		return fmt.Errorf("cover edit entry: %w", err)
	}
	openScript := fmt.Sprintf(`(() => {
		const el = document.querySelector(%q);
		if (!el) return false;
		el.click();
		return true;
	})()`, w.opts.CoverEditSelector)
	if opened, err := page.Eval(ctx, openScript); err != nil {
		return err
	} else if ok, _ := opened.(bool); !ok {
		return errors.New("cover edit entry not found")
	}
	if err := w.waitForSelector(ctx, page, w.opts.CoverInput, w.opts.UITimeout); err != nil {
		return fmt.Errorf("cover upload input: %w", err)
	}
	if err := page.Upload(ctx, w.opts.CoverInput, []string{cover}); err != nil {
		return fmt.Errorf("upload cover: %w", err)
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(2 * time.Second):
	}
	if crop != "" {
		if err := w.selectCropRatio(ctx, page, w.opts.CoverModalSelector, crop); err != nil {
			return err
		}
	}
	if err := w.waitForButtonText(ctx, page, w.opts.CoverDoneText, w.opts.UITimeout); err != nil {
		return err
	}
	doneScript := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const button = [...document.querySelectorAll('button, [role="button"]')]
			.find((el) => visible(el) && (el.innerText || '').trim() === %q && !el.disabled);
		if (!button) return false;
		button.click();
		return true;
	})()`, w.opts.CoverDoneText)
	if clicked, err := page.Eval(ctx, doneScript); err != nil {
		return err
	} else if ok, _ := clicked.(bool); !ok {
		return errors.New("cover confirmation button was not clickable")
	}
	deadline := time.Now().Add(w.opts.UITimeout)
	for {
		open, err := page.Eval(ctx, `(() => {
			const modal = document.querySelector('.cover-modal');
			return !!modal && !!(modal.offsetWidth || modal.offsetHeight || modal.getClientRects().length);
		})()`)
		if err == nil {
			if stillOpen, ok := open.(bool); ok && !stillOpen {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return errors.New("cover editor did not close")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

const (
	defaultAICoverGenerateSelector  = ".ai-cover-generate-button"
	defaultAICoverCandidateSelector = ".ai-cover-candidate-preview"
	defaultAICoverAgreementSelector = ".ai-cover-agreement-modal"
	defaultAICoverCheckboxSelector  = ".ai-cover-agreement-checkbox"
	defaultAICoverConfirmSelector   = ".ai-cover-agreement-confirm"
	defaultAICoverApplyText         = "设为主封面"
	defaultAICoverAppliedText       = "已设为主封面"
	defaultCoverTemplateTabText     = "模版"
	defaultCoverTemplateMaterials   = ".cover-modal .materials-area .material"
)

func (w *PublishWorkflow) openCoverEditor(ctx context.Context, page *platform.Page) error {
	if err := w.waitForSelector(ctx, page, w.opts.CoverEditSelector, w.opts.UITimeout); err != nil {
		return fmt.Errorf("cover edit entry: %w", err)
	}
	script := fmt.Sprintf(`(() => {
		const el = document.querySelector(%q);
		if (!el) return false;
		el.click();
		return true;
	})()`, w.opts.CoverEditSelector)
	opened, err := page.Eval(ctx, script)
	if err != nil {
		return err
	}
	if ok, _ := opened.(bool); !ok {
		return errors.New("cover edit entry not found")
	}
	if err := w.waitForSelector(ctx, page, w.opts.CoverModalSelector, w.opts.UITimeout); err != nil {
		return fmt.Errorf("cover editor: %w", err)
	}
	return nil
}

func (w *PublishWorkflow) openImageCoverEditor(ctx context.Context, page *platform.Page) error {
	if err := w.waitForSelector(ctx, page, w.opts.ImageEditSelector, w.opts.UITimeout); err != nil {
		return fmt.Errorf("image edit button: %w", err)
	}
	script := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const button = [...document.querySelectorAll(%q)].find(visible);
		if (!button) return false;
		button.click();
		return true;
	})()`, w.opts.ImageEditSelector)
	opened, err := page.Eval(ctx, script)
	if err != nil {
		return err
	}
	if ok, _ := opened.(bool); !ok {
		return errors.New("image edit button not found")
	}
	if err := w.waitForSelector(ctx, page, w.opts.ImageEditorSelector, w.opts.UITimeout); err != nil {
		return fmt.Errorf("image editor: %w", err)
	}
	return nil
}

func (w *PublishWorkflow) completeCoverEditor(ctx context.Context, page *platform.Page, modalSelector string) error {
	if err := w.waitForButtonText(ctx, page, w.opts.CoverDoneText, w.opts.UITimeout); err != nil {
		return err
	}
	doneScript := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const button = [...document.querySelectorAll('button, [role="button"]')]
			.find((el) => visible(el) && (el.innerText || '').trim() === %q && !el.disabled);
		if (!button) return false;
		button.click();
		return true;
	})()`, w.opts.CoverDoneText)
	clicked, err := page.Eval(ctx, doneScript)
	if err != nil {
		return err
	}
	if ok, _ := clicked.(bool); !ok {
		return errors.New("cover confirmation button was not clickable")
	}
	deadline := time.Now().Add(w.opts.UITimeout)
	for {
		open, err := page.Eval(ctx, fmt.Sprintf(`(() => {
			const modal = document.querySelector(%q);
			return !!modal && !!(modal.offsetWidth || modal.offsetHeight || modal.getClientRects().length);
		})()`, modalSelector))
		if err == nil {
			if stillOpen, ok := open.(bool); ok && !stillOpen {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return errors.New("cover editor did not close")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func (w *PublishWorkflow) setCoverTemplate(ctx context.Context, page *platform.Page, mediaType, template string, index int) error {
	template = strings.TrimSpace(template)
	if template == "" {
		return errors.New("cover_template is empty")
	}
	modalSelector := w.opts.CoverModalSelector
	if mediaType == "image" {
		modalSelector = w.opts.ImageEditorSelector
		if err := w.openImageCoverEditor(ctx, page); err != nil {
			return err
		}
	} else if err := w.openCoverEditor(ctx, page); err != nil {
		return err
	}
	if err := w.activateCoverTemplateTab(ctx, page, modalSelector); err != nil {
		return err
	}
	if template == "无模板" {
		if err := w.selectCoverTemplateMaterial(ctx, page, modalSelector, -1, "无模板"); err != nil {
			return err
		}
	} else {
		if err := w.selectCoverTemplateCategory(ctx, page, modalSelector, template); err != nil {
			return err
		}
		if err := w.selectCoverTemplateMaterial(ctx, page, modalSelector, index, ""); err != nil {
			return err
		}
	}
	return w.completeCoverEditor(ctx, page, modalSelector)
}

func (w *PublishWorkflow) activateCoverTemplateTab(ctx context.Context, page *platform.Page, modalSelector string) error {
	deadline := time.Now().Add(w.opts.UITimeout)
	for {
		script := fmt.Sprintf(`(() => {
			const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
			const modal = document.querySelector(%q);
			if (!modal) return false;
			if (modal.querySelectorAll('.tab-container .tab').length > 0) return true;
			const tab = [...modal.querySelectorAll('*')].find((el) => visible(el) && (el.innerText || '').trim() === %q);
			if (!tab) return false;
			tab.click();
			return false;
		})()`, modalSelector, defaultCoverTemplateTabText)
		ready, err := page.Eval(ctx, script)
		if err == nil {
			if ok, _ := ready.(bool); ok {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return errors.New("cover template tab was not found")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func (w *PublishWorkflow) selectCoverTemplateCategory(ctx context.Context, page *platform.Page, modalSelector, category string) error {
	script := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const modal = document.querySelector(%q);
		if (!modal) return false;
		const matches = [...modal.querySelectorAll('*')]
			.filter((el) => visible(el) && (el.innerText || '').trim() === %q)
			.sort((a, b) => a.querySelectorAll('*').length - b.querySelectorAll('*').length);
		if (!matches.length) return false;
		const item = matches[0].closest('.item') || matches[0];
		item.click();
		return true;
	})()`, modalSelector, category)
	deadline := time.Now().Add(w.opts.UITimeout)
	for {
		ready, err := page.Eval(ctx, script)
		if err == nil {
			if ok, _ := ready.(bool); ok {
				return nil
			}
		}
		if time.Now().After(deadline) {
			detail, _ := page.Eval(ctx, fmt.Sprintf(`(() => {
				const modal = document.querySelector(%q);
				return modal ? (modal.innerText || '').slice(0, 500) : '';
			})()`, modalSelector))
			return fmt.Errorf("cover template category %q was not found; modal=%v", category, detail)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func (w *PublishWorkflow) selectCoverTemplateMaterial(ctx context.Context, page *platform.Page, modalSelector string, index int, exactText string) error {
	script := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const modal = document.querySelector(%q);
		if (!modal) return false;
		const materials = [...modal.querySelectorAll('.materials-area .material')].filter(visible);
		let item;
		if (%q !== '') {
			item = materials.find((el) => (el.innerText || '').trim() === %q);
		} else {
			const templates = materials.filter((el) => (el.innerText || '').trim() !== '无模板');
			item = templates[%d];
		}
		if (!item) return false;
		item.click();
		return true;
	})()`, modalSelector, exactText, exactText, index)
	deadline := time.Now().Add(w.opts.UITimeout)
	for {
		ready, err := page.Eval(ctx, script)
		if err == nil {
			if ok, _ := ready.(bool); ok {
				return nil
			}
		}
		if time.Now().After(deadline) {
			if exactText != "" {
				return fmt.Errorf("cover template %q was not found", exactText)
			}
			return fmt.Errorf("cover template index %d was not found", index)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func (w *PublishWorkflow) setAICover(ctx context.Context, page *platform.Page, index int) error {
	if err := w.waitForSelector(ctx, page, defaultAICoverGenerateSelector, w.opts.UITimeout); err != nil {
		return fmt.Errorf("AI cover button: %w", err)
	}
	clickScript := fmt.Sprintf(`(() => {
		const button = document.querySelector(%q);
		if (!button) return false;
		button.click();
		return true;
	})()`, defaultAICoverGenerateSelector)
	if clicked, err := page.Eval(ctx, clickScript); err != nil {
		return err
	} else if ok, _ := clicked.(bool); !ok {
		return errors.New("AI cover button not found")
	}
	deadline := time.Now().Add(w.opts.UploadTimeout)
	agreementHandled := false
	for {
		raw, err := page.Eval(ctx, fmt.Sprintf(`JSON.stringify({
			agreement: !!document.querySelector(%q),
			candidates: document.querySelectorAll(%q).length,
			done: (document.body.innerText || '').includes('已为你生成封面')
		})`, defaultAICoverAgreementSelector, defaultAICoverCandidateSelector))
		if err == nil {
			var state struct {
				Agreement  bool `json:"agreement"`
				Candidates int  `json:"candidates"`
				Done       bool `json:"done"`
			}
			if json.Unmarshal([]byte(fmt.Sprint(raw)), &state) == nil {
				if state.Agreement {
					if agreementHandled {
						// The checkbox may not have registered yet; retry confirm.
					}
					if !agreementHandled {
						if err := w.acceptAICoverAgreement(ctx, page); err != nil {
							return err
						}
						agreementHandled = true
					}
				}
				if state.Done && state.Candidates > index {
					break
				}
			}
		}
		if time.Now().After(deadline) {
			return errors.New("AI cover candidates did not appear")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
	selectScript := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const candidates = [...document.querySelectorAll(%q)].filter(visible);
		const candidate = candidates[%d];
		if (!candidate) return false;
		candidate.click();
		return true;
	})()`, defaultAICoverCandidateSelector, index)
	if clicked, err := page.Eval(ctx, selectScript); err != nil {
		return err
	} else if ok, _ := clicked.(bool); !ok {
		return fmt.Errorf("AI cover candidate %d was not clickable", index)
	}
	if err := w.waitForButtonText(ctx, page, defaultAICoverApplyText, w.opts.UITimeout); err != nil {
		return err
	}
	applyScript := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const button = [...document.querySelectorAll('button, [role="button"]')]
			.find((el) => visible(el) && (el.innerText || '').trim() === %q && !el.disabled);
		if (!button) return false;
		button.click();
		return true;
	})()`, defaultAICoverApplyText)
	if clicked, err := page.Eval(ctx, applyScript); err != nil {
		return err
	} else if ok, _ := clicked.(bool); !ok {
		return errors.New("AI cover apply button was not clickable")
	}
	appliedDeadline := time.Now().Add(w.opts.UITimeout)
	for {
		raw, err := page.Eval(ctx, fmt.Sprintf(`(() => (document.body.innerText || '').includes(%q))()`, defaultAICoverAppliedText))
		if err == nil {
			if applied, ok := raw.(bool); ok && applied {
				return nil
			}
		}
		if time.Now().After(appliedDeadline) {
			return errors.New("AI cover did not report applied state")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func (w *PublishWorkflow) setImageAICover(ctx context.Context, page *platform.Page, index int) error {
	if err := w.waitForSelector(ctx, page, ".ai-image-cover-entry", w.opts.UITimeout); err != nil {
		return fmt.Errorf("image AI cover entry: %w", err)
	}
	if _, err := page.Eval(ctx, `(() => {
		const entry = document.querySelector('.ai-image-cover-entry');
		if (entry && !entry.classList.contains('is-expanded')) entry.click();
		return !!entry;
	})()`); err != nil {
		return err
	}
	if err := w.waitForSelector(ctx, page, ".ai-image-cover__generate", w.opts.UITimeout); err != nil {
		return fmt.Errorf("image AI cover generate button: %w", err)
	}
	if _, err := page.Eval(ctx, `document.querySelector('.ai-image-cover__generate').click()`); err != nil {
		return err
	}
	deadline := time.Now().Add(w.opts.UploadTimeout)
	agreementHandled := false
	for {
		raw, err := page.Eval(ctx, fmt.Sprintf(`JSON.stringify({
			agreement: !!document.querySelector(%q),
			candidates: document.querySelectorAll('.ai-image-cover__apply').length,
			done: (document.body.innerText || '').includes('已为你优化封面')
		})`, defaultAICoverAgreementSelector))
		if err == nil {
			var state struct {
				Agreement  bool `json:"agreement"`
				Candidates int  `json:"candidates"`
				Done       bool `json:"done"`
			}
			if json.Unmarshal([]byte(fmt.Sprint(raw)), &state) == nil {
				if state.Agreement && !agreementHandled {
					if err := w.acceptAICoverAgreement(ctx, page); err != nil {
						return err
					}
					agreementHandled = true
				}
				if state.Done && state.Candidates > index {
					break
				}
			}
		}
		if time.Now().After(deadline) {
			return errors.New("image AI cover candidates did not appear")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
	applyScript := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const buttons = [...document.querySelectorAll('.ai-image-cover__apply')].filter(visible);
		const button = buttons[%d];
		if (!button || button.disabled) return false;
		button.click();
		return true;
	})()`, index)
	if clicked, err := page.Eval(ctx, applyScript); err != nil {
		return err
	} else if ok, _ := clicked.(bool); !ok {
		return fmt.Errorf("image AI cover candidate %d was not clickable", index)
	}
	return nil
}

func (w *PublishWorkflow) acceptAICoverAgreement(ctx context.Context, page *platform.Page) error {
	checkboxScript := fmt.Sprintf(`(() => {
		const label = document.querySelector(%q);
		if (!label) return false;
		if (label.querySelector('.unchecked')) label.click();
		return true;
	})()`, defaultAICoverCheckboxSelector)
	if _, err := page.Eval(ctx, checkboxScript); err != nil {
		return err
	}
	time.Sleep(500 * time.Millisecond)
	deadline := time.Now().Add(w.opts.UITimeout)
	confirmScript := fmt.Sprintf(`(() => {
		const button = document.querySelector(%q);
		if (!button || button.disabled) return false;
		button.click();
		return true;
	})()`, defaultAICoverConfirmSelector)
	for {
		clicked, err := page.Eval(ctx, confirmScript)
		if err == nil {
			if ok, _ := clicked.(bool); ok {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return errors.New("AI cover agreement was not confirmable")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func (w *PublishWorkflow) cropImageCover(ctx context.Context, page *platform.Page, crop string) error {
	if err := w.waitForSelector(ctx, page, w.opts.ImageEditSelector, w.opts.UITimeout); err != nil {
		return fmt.Errorf("image edit button: %w", err)
	}
	openScript := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const button = [...document.querySelectorAll(%q)].find((el) => visible(el) && !el.disabled);
		if (!button) return false;
		button.click();
		return true;
	})()`, w.opts.ImageEditSelector)
	if opened, err := page.Eval(ctx, openScript); err != nil {
		return err
	} else if ok, _ := opened.(bool); !ok {
		return errors.New("image edit button was not clickable")
	}
	if err := w.waitForSelector(ctx, page, w.opts.ImageEditorSelector, w.opts.UITimeout); err != nil {
		return fmt.Errorf("image editor: %w", err)
	}
	if err := w.selectCropRatio(ctx, page, w.opts.ImageEditorSelector, crop); err != nil {
		return err
	}
	if err := w.waitForButtonText(ctx, page, w.opts.CoverDoneText, w.opts.UITimeout); err != nil {
		return err
	}
	doneScript := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const button = [...document.querySelectorAll('button, [role="button"]')]
			.find((el) => visible(el) && (el.innerText || '').trim() === %q && !el.disabled);
		if (!button) return false;
		button.click();
		return true;
	})()`, w.opts.CoverDoneText)
	if clicked, err := page.Eval(ctx, doneScript); err != nil {
		return err
	} else if ok, _ := clicked.(bool); !ok {
		return errors.New("image editor confirmation button was not clickable")
	}
	deadline := time.Now().Add(w.opts.UITimeout)
	for {
		open, err := page.Eval(ctx, fmt.Sprintf(`!!document.querySelector(%q)`, w.opts.ImageEditorSelector))
		if err == nil {
			if stillOpen, ok := open.(bool); ok && !stillOpen {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return errors.New("image editor did not close")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func (w *PublishWorkflow) selectCropRatio(ctx context.Context, page *platform.Page, modalSelector, crop string) error {
	tabScript := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const modal = document.querySelector(%q);
		if (!modal) return false;
		const tab = [...modal.querySelectorAll('*')]
			.find((el) => visible(el) && (el.innerText || '').trim() === %q);
		if (!tab) return false;
		tab.click();
		return true;
	})()`, modalSelector, w.opts.CropTabText)
	deadline := time.Now().Add(w.opts.UITimeout)
	for {
		clicked, err := page.Eval(ctx, tabScript)
		if err != nil {
			return err
		}
		if ok, _ := clicked.(bool); ok {
			break
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("crop tab %q was not clickable", w.opts.CropTabText)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
	ratioScript := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const modal = document.querySelector(%q);
		if (!modal) return false;
		return [...modal.querySelectorAll(%q)]
			.some((el) => visible(el) && (el.innerText || '').trim() === %q);
	})()`, modalSelector, w.opts.CropRatioSelector, crop)
	deadline = time.Now().Add(w.opts.UITimeout)
	for {
		ready, err := page.Eval(ctx, ratioScript)
		if err == nil {
			if found, ok := ready.(bool); ok && found {
				break
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("crop ratio %q was not found", crop)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
	clickScript := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const modal = document.querySelector(%q);
		if (!modal) return false;
		const ratio = [...modal.querySelectorAll(%q)]
			.find((el) => visible(el) && (el.innerText || '').trim() === %q);
		if (!ratio) return false;
		ratio.click();
		return true;
	})()`, modalSelector, w.opts.CropRatioSelector, crop)
	if clicked, err := page.Eval(ctx, clickScript); err != nil {
		return err
	} else if ok, _ := clicked.(bool); !ok {
		return fmt.Errorf("crop ratio %q was not clickable", crop)
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(300 * time.Millisecond):
	}
	return nil
}

func (w *PublishWorkflow) waitForButtonText(ctx context.Context, page *platform.Page, text string, timeout time.Duration) error {
	script := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		return [...document.querySelectorAll('button, [role="button"]')].some((el) =>
			visible(el) && (el.innerText || '').trim() === %q && !el.disabled);
	})()`, text)
	deadline := time.Now().Add(timeout)
	for {
		raw, err := page.Eval(ctx, script)
		if err == nil {
			if ready, ok := raw.(bool); ok && ready {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("button %q was not ready", text)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func (w *PublishWorkflow) applyPublishOptions(ctx context.Context, page *platform.Page, input Input) error {
	w.dismissGuide(ctx, page)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(750 * time.Millisecond):
	}
	if err := w.setVisibility(ctx, page, input.Visibility, input.VisibilityUsers, input.VisibilityUserIDs); err != nil {
		return fmt.Errorf("set visibility: %w", err)
	}
	if input.ScheduledAt != "" {
		if err := w.setScheduledAt(ctx, page, input.ScheduledAt); err != nil {
			return fmt.Errorf("set scheduled publish: %w", err)
		}
	}
	return nil
}

func (w *PublishWorkflow) dismissGuide(ctx context.Context, page *platform.Page) {
	script := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const button = [...document.querySelectorAll('button, [role="button"]')]
			.find((el) => visible(el) && (el.innerText || '').trim() === %q);
		if (!button) return false;
		button.click();
		return true;
	})()`, w.opts.GuideDismissText)
	_, _ = page.Eval(ctx, script)
}

func (w *PublishWorkflow) setVisibility(ctx context.Context, page *platform.Page, visibility string, users, userIDs []string) error {
	target, normal := visibilityLabels[visibility]
	custom := false
	if !normal {
		target, custom = customVisibilityLabels[visibility]
		if !custom {
			return fmt.Errorf("unsupported visibility %q", visibility)
		}
	}
	labels := []string{
		visibilityLabels["public"],
		visibilityLabels["private"],
		visibilityLabels["mutual"],
		customVisibilityLabels["include"],
		customVisibilityLabels["exclude"],
	}
	labelsJSON, _ := json.Marshal(labels)
	script := fmt.Sprintf(`(() => {
		const labels = %s;
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const description = (el) => (el.querySelector('.d-select-description')?.textContent || '').trim();
		const control = [...document.querySelectorAll(%q)]
			.find((el) => visible(el) && labels.includes(description(el)));
		if (!control) return {ok:false, reason:'visibility control not found'};
		if (description(control) === %q) return {ok:true, already:true};
		control.id = 'lionrpa-visibility-control';
		control.scrollIntoView({block: 'center'});
		return {ok:true};
	})()`, labelsJSON, w.opts.VisibilityControl, target)
	raw, err := page.Eval(ctx, script)
	if err != nil {
		return err
	}
	var state struct {
		OK      bool   `json:"ok"`
		Already bool   `json:"already"`
		Reason  string `json:"reason"`
	}
	if err := decodeResult(raw, &state); err != nil {
		return err
	}
	if !state.OK {
		return errors.New(state.Reason)
	}
	if state.Already && !custom {
		return nil
	}
	if err := page.Click(ctx, "#lionrpa-visibility-control"); err != nil {
		return err
	}
	optionScript := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		return [...document.querySelectorAll(%q)].some((el) => visible(el) && (el.innerText || '').trim() === %q);
	})()`, w.opts.VisibilityOption, target)
	waitOption := func(timeout time.Duration) bool {
		deadline := time.Now().Add(timeout)
		for {
			ready, evalErr := page.Eval(ctx, optionScript)
			if evalErr == nil {
				if found, ok := ready.(bool); ok && found {
					return true
				}
			}
			if time.Now().After(deadline) {
				return false
			}
			select {
			case <-ctx.Done():
				return false
			case <-time.After(w.opts.PollInterval):
			}
		}
	}
	if !waitOption(2 * time.Second) {
		// A first click can be consumed closing the hashtag autocomplete.
		if err := page.Click(ctx, "#lionrpa-visibility-control"); err != nil {
			return err
		}
		if !waitOption(w.opts.UITimeout) {
			return errors.New("visibility option was not found")
		}
	}
	clickScript := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const option = [...document.querySelectorAll(%q)]
			.find((el) => visible(el) && (el.innerText || '').trim() === %q);
		if (!option) return false;
		option.click();
		return true;
	})()`, w.opts.VisibilityOption, target)
	clicked, err := page.Eval(ctx, clickScript)
	if err != nil {
		return err
	}
	if ok, _ := clicked.(bool); !ok {
		return errors.New("visibility option was not clickable")
	}
	if custom {
		if err := w.selectVisibilityUsers(ctx, page, users, userIDs); err != nil {
			return err
		}
	}
	verifyScript := fmt.Sprintf(`(() => {
		const labels = %s;
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		return [...document.querySelectorAll('.d-select-description')]
			.some((el) => visible(el) && labels.includes((el.textContent || '').trim()) && (el.textContent || '').trim() === %q);
	})()`, labelsJSON, target)
	verified, err := page.Eval(ctx, verifyScript)
	if err != nil {
		return err
	}
	if ok, _ := verified.(bool); !ok {
		return fmt.Errorf("visibility did not change to %s", target)
	}
	return nil
}

func (w *PublishWorkflow) selectVisibilityUsers(ctx context.Context, page *platform.Page, users, userIDs []string) error {
	if err := w.waitForSelector(ctx, page, w.opts.VisibilityUserSearch, w.opts.UITimeout); err != nil {
		return fmt.Errorf("visibility user modal: %w", err)
	}
	if len(userIDs) > 0 {
		if err := installVisibilityUserSearchHook(ctx, page); err != nil {
			return fmt.Errorf("install visibility user search hook: %w", err)
		}
	}
	for _, user := range users {
		if err := w.selectVisibilityUser(ctx, page, user); err != nil {
			return err
		}
	}
	for _, userID := range userIDs {
		if err := w.selectVisibilityUserByID(ctx, page, userID); err != nil {
			return err
		}
	}
	confirmScript := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const modal = document.querySelector(%q);
		if (!modal) return false;
		const button = [...modal.querySelectorAll('button, [role="button"]')]
			.find((el) => visible(el) && (el.innerText || '').trim() === %q && !el.disabled);
		if (!button) return false;
		button.click();
		return true;
	})()`, w.opts.VisibilityUserModal, w.opts.VisibilityUserConfirm)
	clicked, err := page.Eval(ctx, confirmScript)
	if err != nil {
		return err
	}
	if ok, _ := clicked.(bool); !ok {
		return errors.New("visibility confirm button was not clickable")
	}
	deadline := time.Now().Add(w.opts.UITimeout)
	for {
		open, err := page.Eval(ctx, fmt.Sprintf(`!!document.querySelector(%q)`, w.opts.VisibilityUserModal))
		if err == nil {
			if stillOpen, ok := open.(bool); ok && !stillOpen {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return errors.New("visibility user modal did not close")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func (w *PublishWorkflow) selectVisibilityUser(ctx context.Context, page *platform.Page, name string) error {
	if err := page.Fill(ctx, w.opts.VisibilityUserSearch, ""); err != nil {
		return err
	}
	if err := page.Type(ctx, w.opts.VisibilityUserSearch, name); err != nil {
		return fmt.Errorf("type visibility user %q: %w", name, err)
	}
	itemScript := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const modal = document.querySelector(%q);
		if (!modal) return false;
		return [...modal.querySelectorAll('.user-list:not(.selected) ' + %q)].some((el) =>
			visible(el) && (el.innerText || '').trim() === %q);
	})()`, w.opts.VisibilityUserModal, w.opts.VisibilityUserItem, name)
	deadline := time.Now().Add(w.opts.UITimeout)
	for {
		ready, err := page.Eval(ctx, itemScript)
		if err == nil {
			if found, ok := ready.(bool); ok && found {
				break
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("visibility user %q was not found", name)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
	clickScript := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const modal = document.querySelector(%q);
		if (!modal) return false;
		const item = [...modal.querySelectorAll('.user-list:not(.selected) ' + %q)].find((el) =>
			visible(el) && (el.innerText || '').trim() === %q);
		if (!item) return false;
		item.click();
		return true;
	})()`, w.opts.VisibilityUserModal, w.opts.VisibilityUserItem, name)
	clicked, err := page.Eval(ctx, clickScript)
	if err != nil {
		return err
	}
	if ok, _ := clicked.(bool); !ok {
		return fmt.Errorf("visibility user %q was not clickable", name)
	}
	selectedScript := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const modal = document.querySelector(%q);
		if (!modal) return false;
		return [...modal.querySelectorAll('.user-list.selected ' + %q)].some((el) =>
			visible(el) && (el.innerText || '').trim() === %q);
	})()`, w.opts.VisibilityUserModal, w.opts.VisibilityUserItem, name)
	deadline = time.Now().Add(w.opts.UITimeout)
	for {
		selected, err := page.Eval(ctx, selectedScript)
		if err == nil {
			if ok, _ := selected.(bool); ok {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("visibility user %q was not selected", name)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func installVisibilityUserSearchHook(ctx context.Context, page *platform.Page) error {
	_, err := page.Eval(ctx, `(() => {
		if (window.__lionrpaUserSearchHooked) return true;
		window.__lionrpaUserSearchHooked = true;
		window.__lionrpaUserSearch = [];
		const originalOpen = XMLHttpRequest.prototype.open;
		const originalSend = XMLHttpRequest.prototype.send;
		XMLHttpRequest.prototype.open = function(method, url) {
			this.__lionrpaURL = String(url || '');
			return originalOpen.apply(this, arguments);
		};
		XMLHttpRequest.prototype.send = function() {
			this.addEventListener('load', () => {
				try {
					if (String(this.__lionrpaURL || '').includes('/note_privacy/search/user')) {
						window.__lionrpaUserSearch.push({url: this.__lionrpaURL, body: this.responseText});
					}
				} catch (e) {}
			});
			return originalSend.apply(this, arguments);
		};
		if (window.fetch) {
			const originalFetch = window.fetch;
			window.fetch = async function(input, init) {
				const response = await originalFetch.apply(this, arguments);
				try {
					const url = typeof input === 'string' ? input : (input && input.url) || '';
					if (String(url).includes('/note_privacy/search/user')) {
						const clone = response.clone();
						window.__lionrpaUserSearch.push({url: String(url), body: await clone.text()});
					}
				} catch (e) {}
				return response;
			};
		}
		return true;
	})()`)
	return err
}

func (w *PublishWorkflow) selectVisibilityUserByID(ctx context.Context, page *platform.Page, userID string) error {
	userID = strings.ToLower(strings.TrimSpace(userID))
	if !visibilityUserIDPattern.MatchString(userID) {
		return fmt.Errorf("visibility user ID %q must be a 24-character XHS user ID", userID)
	}
	if _, err := page.Eval(ctx, `window.__lionrpaUserSearch = []`); err != nil {
		return err
	}
	if err := page.Fill(ctx, w.opts.VisibilityUserSearch, ""); err != nil {
		return err
	}
	if err := page.Type(ctx, w.opts.VisibilityUserSearch, userID); err != nil {
		return fmt.Errorf("type visibility user ID %q: %w", userID, err)
	}
	responseScript := fmt.Sprintf(`(() => {
		const entries = window.__lionrpaUserSearch || [];
		for (const entry of entries) {
			try {
				const url = new URL(entry.url, location.href);
				if ((url.searchParams.get('keyword') || '').toLowerCase() === %q) return entry.body;
			} catch (e) {}
		}
		return null;
	})()`, userID)
	deadline := time.Now().Add(w.opts.UITimeout)
	var body string
	for {
		raw, err := page.Eval(ctx, responseScript)
		if err == nil {
			if value, ok := raw.(string); ok && value != "" {
				body = value
				break
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("visibility user ID %q search response was not found", userID)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
	index, nickname, err := findVisibilityUser(body, userID)
	if err != nil {
		return err
	}
	return w.selectVisibilityUserAt(ctx, page, index, nickname)
}

func findVisibilityUser(body, userID string) (int, string, error) {
	var response struct {
		Success bool   `json:"success"`
		Code    int    `json:"code"`
		Msg     string `json:"msg"`
		Data    struct {
			UserList []struct {
				UserID   string `json:"user_id"`
				NickName string `json:"nick_name"`
			} `json:"user_list"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		return 0, "", fmt.Errorf("decode XHS visibility user search response: %w", err)
	}
	if !response.Success || response.Code != 0 {
		return 0, "", fmt.Errorf("XHS visibility user search failed: code=%d msg=%s", response.Code, response.Msg)
	}
	for index, user := range response.Data.UserList {
		if strings.EqualFold(user.UserID, userID) {
			if strings.TrimSpace(user.NickName) == "" {
				return 0, "", fmt.Errorf("XHS visibility user %q has no nickname", userID)
			}
			return index, user.NickName, nil
		}
	}
	return 0, "", fmt.Errorf("XHS visibility user ID %q was not found", userID)
}

func (w *PublishWorkflow) selectVisibilityUserAt(ctx context.Context, page *platform.Page, index int, nickname string) error {
	itemScript := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const modal = document.querySelector(%q);
		if (!modal) return false;
		const items = [...modal.querySelectorAll(%q)].filter(visible);
		const item = items[%d];
		if (!item) return false;
		return (item.innerText || '').trim() === %q;
	})()`, w.opts.VisibilityUserModal, ".user-list:not(.selected) "+w.opts.VisibilityUserItem, index, nickname)
	deadline := time.Now().Add(w.opts.UITimeout)
	for {
		ready, err := page.Eval(ctx, itemScript)
		if err == nil {
			if found, ok := ready.(bool); ok && found {
				break
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("visibility user %q at result index %d was not found", nickname, index)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
	clickScript := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const modal = document.querySelector(%q);
		if (!modal) return false;
		const items = [...modal.querySelectorAll(%q)].filter(visible);
		const item = items[%d];
		if (!item || (item.innerText || '').trim() !== %q) return false;
		item.click();
		return true;
	})()`, w.opts.VisibilityUserModal, ".user-list:not(.selected) "+w.opts.VisibilityUserItem, index, nickname)
	clicked, err := page.Eval(ctx, clickScript)
	if err != nil {
		return err
	}
	if ok, _ := clicked.(bool); !ok {
		return fmt.Errorf("visibility user %q at result index %d was not clickable", nickname, index)
	}
	selectedScript := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const modal = document.querySelector(%q);
		if (!modal) return false;
		return [...modal.querySelectorAll('.user-list.selected ' + %q)].some((el) =>
			visible(el) && (el.innerText || '').trim() === %q);
	})()`, w.opts.VisibilityUserModal, w.opts.VisibilityUserItem, nickname)
	deadline = time.Now().Add(w.opts.UITimeout)
	for {
		selected, err := page.Eval(ctx, selectedScript)
		if err == nil {
			if ok, _ := selected.(bool); ok {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("visibility user %q was not selected", nickname)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func (w *PublishWorkflow) setScheduledAt(ctx context.Context, page *platform.Page, scheduledAt string) error {
	script := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const card = [...document.querySelectorAll('.custom-switch-card')]
			.find((el) => visible(el) && (el.innerText || '').includes(%q));
		if (!card) return {ok:false, reason:'schedule switch not found'};
		const input = document.querySelector(%q);
		if (input && visible(input)) return {ok:true};
		const simulator = card.querySelector('.d-switch-simulator');
		if (simulator && simulator.classList.contains('unchecked')) {
			(card.querySelector('.d-switch') || simulator).click();
		}
		return {ok:true};
	})()`, w.opts.ScheduleSwitchText, w.opts.ScheduleInput)
	raw, err := page.Eval(ctx, script)
	if err != nil {
		return err
	}
	var state struct {
		OK     bool   `json:"ok"`
		Reason string `json:"reason"`
	}
	if err := decodeResult(raw, &state); err != nil {
		return err
	}
	if !state.OK {
		return errors.New(state.Reason)
	}
	if err := w.waitForSelector(ctx, page, w.opts.ScheduleInput, w.opts.UITimeout); err != nil {
		return err
	}
	focusScript := fmt.Sprintf(`(() => {
		const el = document.querySelector(%q);
		if (!el) return false;
		el.focus();
		el.click();
		return true;
	})()`, w.opts.ScheduleInput)
	if focused, err := page.Eval(ctx, focusScript); err != nil {
		return fmt.Errorf("focus schedule input: %w", err)
	} else if ok, _ := focused.(bool); !ok {
		return errors.New("schedule input not found")
	}
	if err := page.Press(ctx, w.opts.ScheduleInput, "Control+A"); err != nil {
		return fmt.Errorf("select schedule input: %w", err)
	}
	// Do not backspace the cleared value: the date picker may unmount its
	// input when it becomes empty. InsertText replaces the current selection.
	if err := page.Type(ctx, w.opts.ScheduleInput, scheduledAt); err != nil {
		return fmt.Errorf("type schedule: %w", err)
	}
	if err := page.Press(ctx, w.opts.ScheduleInput, "Enter"); err != nil {
		return fmt.Errorf("confirm schedule: %w", err)
	}
	valueScript := fmt.Sprintf(`(() => { const el = document.querySelector(%q); return el ? el.value : null; })()`, w.opts.ScheduleInput)
	value, err := page.Eval(ctx, valueScript)
	if err != nil {
		return err
	}
	if got, _ := value.(string); got != scheduledAt {
		return fmt.Errorf("scheduled time was not applied (got %q, want %q)", got, scheduledAt)
	}
	return nil
}

func decodeResult(raw any, target any) error {
	encoded, err := json.Marshal(raw)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, target)
}

func (w *PublishWorkflow) waitForSelector(ctx context.Context, page *platform.Page, selector string, timeout time.Duration) error {
	script := fmt.Sprintf(`!!document.querySelector(%q)`, selector)
	deadline := time.Now().Add(timeout)
	for {
		raw, err := page.Eval(ctx, script)
		if err == nil {
			if ready, ok := raw.(bool); ok && ready {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return errors.New("selector was not found in time")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func (w *PublishWorkflow) fillEditable(ctx context.Context, page *platform.Page, selector, value string) error {
	script := fmt.Sprintf(`(() => {
		const el = document.querySelector(%q);
		if (!el) return {ok:false, reason:'element not found'};
		el.focus();
		if (el.isContentEditable) {
			document.execCommand('selectAll', false, null);
			document.execCommand('insertText', false, %q);
			el.dispatchEvent(new InputEvent('input', {bubbles:true, inputType:'insertText', data:%q}));
		} else {
			const proto = el instanceof HTMLTextAreaElement ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype;
			const setter = Object.getOwnPropertyDescriptor(proto, 'value').set;
			setter.call(el, %q);
			el.dispatchEvent(new Event('input', {bubbles:true}));
			el.dispatchEvent(new Event('change', {bubbles:true}));
		}
		return {ok:true, text: String(el.value !== undefined ? el.value : (el.innerText || '')).trim()};
	})()`, selector, value, value, value)
	raw, err := page.Eval(ctx, script)
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return err
	}
	var result struct {
		OK     bool   `json:"ok"`
		Reason string `json:"reason"`
		Text   string `json:"text"`
	}
	if err := json.Unmarshal(encoded, &result); err != nil {
		return err
	}
	if !result.OK {
		return errors.New(result.Reason)
	}
	if strings.TrimSpace(result.Text) == "" {
		return errors.New("field remained empty after input")
	}
	return nil
}

func (w *PublishWorkflow) waitForPublishButton(ctx context.Context, page *platform.Page, timeout time.Duration) error {
	script := fmt.Sprintf(`(() => {
		const host = document.querySelector('xhs-publish-btn');
		if (host && host.getAttribute('submit-disabled') === 'false' &&
			host.getAttribute('submit-loading') === 'false' &&
			host.getAttribute('is-publish') !== 'false') return true;
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		return [...document.querySelectorAll('button, [role="button"]')].some((el) =>
			visible(el) && (el.innerText || '').trim() === %q && !el.disabled &&
			!String(el.className || '').includes('disabled'));
	})()`, w.opts.PublishButtonText)
	deadline := time.Now().Add(timeout)
	for {
		raw, err := page.Eval(ctx, script)
		if err == nil {
			if ready, ok := raw.(bool); ok && ready {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return errors.New("publish button was not ready")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func (w *PublishWorkflow) clickPublish(ctx context.Context, page *platform.Page) error {
	script := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const buttons = [...document.querySelectorAll('button, [role="button"]')]
			.filter((el) => visible(el) && (el.innerText || '').trim() === %q && !el.disabled);
		if (buttons.length) {
			buttons[buttons.length - 1].click();
			return 'button';
		}
		const host = document.querySelector('xhs-publish-btn');
		if (!host) return '';
		if (host.getAttribute('submit-disabled') === 'true') return 'disabled';
		host.dispatchEvent(new CustomEvent('submit', {bubbles: true}));
		host.dispatchEvent(new CustomEvent('publish', {bubbles: true}));
		host.dispatchEvent(new MouseEvent('click', {bubbles: true, cancelable: true}));
		return 'host-events';
	})()`, w.opts.PublishButtonText)
	raw, err := page.Eval(ctx, script)
	if err != nil {
		return err
	}
	switch mode, _ := raw.(string); mode {
	case "button", "host-events":
		return nil
	case "disabled":
		return errors.New("publish button is disabled")
	default:
		return errors.New("publish button was not clickable")
	}
}

func (w *PublishWorkflow) waitForPublishResult(ctx context.Context, page *platform.Page, timeout time.Duration) (bool, error) {
	script := `(() => {
		const text = document.body ? (document.body.innerText || '') : '';
		return {
			url: location.href,
			text: text.slice(0, 5000),
			success: /发布成功|发布完成|笔记已发布|定时发布成功|已设置定时发布|已加入定时发布/.test(text),
			verification: /扫码验证|身份验证|扫码确认|扫码授权/.test(text)
		};
	})()`
	deadline := time.Now().Add(timeout)
	for {
		raw, err := page.Eval(ctx, script)
		if err == nil && raw != nil {
			encoded, encodeErr := json.Marshal(raw)
			if encodeErr == nil {
				var state struct {
					URL          string `json:"url"`
					Success      bool   `json:"success"`
					Verification bool   `json:"verification"`
				}
				if json.Unmarshal(encoded, &state) == nil {
					if state.Verification {
						return true, nil
					}
					if state.Success ||
						strings.Contains(state.URL, "/new/note-manager") || strings.Contains(state.URL, "/new/home") {
						return false, nil
					}
				}
			}
		}
		if time.Now().After(deadline) {
			// The page may keep the compose UI open after a successful publish.
			// Treat the result as unconfirmed and let the note-manager backfill
			// decide; this mirrors the WeChat publish backfill contract.
			return false, nil
		}
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func (w *PublishWorkflow) verificationRequest(ctx context.Context, page *platform.Page) (*human.Request, error) {
	screenshot, err := page.Screenshot(ctx)
	if err != nil {
		return &human.Request{Kind: human.KindOther, Prompt: "请在小红书发布页完成扫码验证后确认。"}, nil
	}
	data, _ := json.Marshal(platform.LoginRequestData{
		URL:         page.URL(ctx),
		ImageBase64: base64.StdEncoding.EncodeToString(screenshot),
		MediaType:   "image/png",
	})
	return &human.Request{Kind: human.KindOther, Prompt: "请在小红书发布页完成扫码验证后确认。", Data: data}, nil
}

func (w *PublishWorkflow) backfill(ctx context.Context, page *platform.Page, title string) (string, string, bool) {
	noteID := ""
	noteURL := ""
	confirmed := false
	_ = page.Navigate(ctx, w.opts.NotesURL)
	script := fmt.Sprintf(`(() => {
		const cards = [...document.querySelectorAll(%q)];
		for (const el of cards) {
			const titleEl = el.querySelector(%q);
			if (!titleEl || (titleEl.innerText || '').trim() !== %q) continue;
			let id = '';
			try {
				const info = JSON.parse(el.getAttribute('data-impression') || '{}');
				id = info?.noteTarget?.value?.noteId || '';
			} catch (e) {}
			if (id) return {id: id, url: %q + id};
		}
		return null;
	})()`, w.opts.NoteCardSelector, w.opts.NoteTitleSelector, title, w.opts.NoteURLBase)
	deadline := time.Now().Add(w.opts.BackfillTimeout)
	for {
		raw, err := page.Eval(ctx, script)
		if err == nil && raw != nil {
			encoded, encodeErr := json.Marshal(raw)
			if encodeErr == nil {
				var result struct {
					ID  string `json:"id"`
					URL string `json:"url"`
				}
				if json.Unmarshal(encoded, &result) == nil && result.ID != "" {
					return result.ID, result.URL, true
				}
			}
		}
		if time.Now().After(deadline) {
			return noteID, noteURL, confirmed
		}
		select {
		case <-ctx.Done():
			return noteID, noteURL, false
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func prepareInput(input *Input, maxImages int) ([]string, string, error) {
	input.AccountID = strings.TrimSpace(input.AccountID)
	if input.AccountID == "" {
		return nil, "", errors.New("account_id is required")
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		return nil, "", errors.New("title is required")
	}
	if utf8.RuneCountInString(input.Title) > defaultMaxTitleRunes {
		return nil, "", fmt.Errorf("title must be at most %d characters", defaultMaxTitleRunes)
	}
	hasVideo := strings.TrimSpace(input.Video) != ""
	hasImages := len(input.Images) > 0
	if hasVideo && hasImages {
		return nil, "", errors.New("provide either video or images, not both")
	}
	if !hasVideo && !hasImages {
		return nil, "", errors.New("video or images is required")
	}
	mediaType := "video"
	input.CoverTemplate = strings.TrimSpace(input.CoverTemplate)
	if input.CoverAI && input.CoverTemplate != "" {
		return nil, "", errors.New("provide either cover_ai or cover_template, not both")
	}
	if input.Cover != "" && (input.CoverAI || input.CoverTemplate != "") {
		return nil, "", errors.New("provide either cover or cover_ai/cover_template, not both")
	}
	if input.CoverAI {
		if !input.AcceptAICoverTerms {
			return nil, "", errors.New("cover_ai requires accept_ai_cover_terms=true")
		}
		if input.CoverAIIndex < 0 {
			return nil, "", errors.New("cover_ai_index must not be negative")
		}
	}
	if input.CoverTemplate != "" && input.CoverTemplateIndex < 0 {
		return nil, "", errors.New("cover_template_index must not be negative")
	}
	if hasImages {
		mediaType = "image"
		if maxImages <= 0 {
			maxImages = defaultMaxImages
		}
		if len(input.Images) > maxImages {
			return nil, "", fmt.Errorf("images must be at most %d", maxImages)
		}
		images := make([]string, 0, len(input.Images))
		for _, item := range input.Images {
			path, err := filepath.Abs(item)
			if err != nil || !regularFile(path) {
				return nil, "", errors.New("image file not found or not readable")
			}
			images = append(images, path)
		}
		input.Images = images
	} else {
		video, err := filepath.Abs(input.Video)
		if err != nil || !regularFile(video) {
			return nil, "", errors.New("video file not found or not readable")
		}
		input.Video = video
	}
	if strings.TrimSpace(input.Cover) != "" {
		if hasImages {
			return nil, "", errors.New("cover is only supported for video notes")
		}
		cover, err := filepath.Abs(input.Cover)
		if err != nil || !regularFile(cover) {
			return nil, "", errors.New("cover file not found or not readable")
		}
		input.Cover = cover
	}
	if hasVideo {
		if input.CoverIndex != 0 || len(input.ImageOrder) > 0 {
			return nil, "", errors.New("cover_index/image_order is only supported for image notes")
		}
		if input.CoverCrop != "" {
			if input.Cover == "" {
				return nil, "", errors.New("cover_crop requires a video cover")
			}
			crop, err := normalizeCoverCrop(input.CoverCrop, "video")
			if err != nil {
				return nil, "", err
			}
			input.CoverCrop = crop
		}
	}
	if hasImages {
		if (input.CoverAI || input.CoverTemplate != "") && input.CoverCrop != "" {
			return nil, "", errors.New("cover_crop cannot be combined with cover_ai/cover_template")
		}
		crop, err := normalizeCoverCrop(input.CoverCrop, "image")
		if err != nil {
			return nil, "", err
		}
		input.CoverCrop = crop
		if input.CoverIndex < 0 || input.CoverIndex >= len(input.Images) {
			return nil, "", errors.New("cover_index is out of range")
		}
		if len(input.ImageOrder) > 0 {
			if input.CoverIndex > 0 {
				return nil, "", errors.New("provide either cover_index or image_order")
			}
			if len(input.ImageOrder) != len(input.Images) {
				return nil, "", errors.New("image_order must contain every image index")
			}
			seen := make([]bool, len(input.Images))
			ordered := make([]string, 0, len(input.Images))
			for _, index := range input.ImageOrder {
				if index < 0 || index >= len(input.Images) || seen[index] {
					return nil, "", errors.New("image_order must be a permutation of image indexes")
				}
				seen[index] = true
				ordered = append(ordered, input.Images[index])
			}
			input.Images = ordered
		} else if input.CoverIndex > 0 {
			cover := input.Images[input.CoverIndex]
			ordered := []string{cover}
			for i, image := range input.Images {
				if i == input.CoverIndex {
					continue
				}
				ordered = append(ordered, image)
			}
			input.Images = ordered
		}
	}
	topics := make([]string, 0, len(input.Topics))
	seen := make(map[string]bool)
	for _, topic := range input.Topics {
		topic = strings.TrimSpace(strings.TrimPrefix(topic, "#"))
		if topic == "" || seen[topic] {
			continue
		}
		seen[topic] = true
		topics = append(topics, topic)
	}
	input.Topics = topics
	visibility, err := normalizeVisibility(input.Visibility)
	if err != nil {
		return nil, "", err
	}
	input.Visibility = visibility
	users := make([]string, 0, len(input.VisibilityUsers))
	seenUsers := make(map[string]bool)
	for _, user := range input.VisibilityUsers {
		user = strings.TrimSpace(user)
		if user == "" || seenUsers[user] {
			continue
		}
		seenUsers[user] = true
		users = append(users, user)
	}
	userIDs := make([]string, 0, len(input.VisibilityUserIDs))
	seenUserIDs := make(map[string]bool)
	for _, userID := range input.VisibilityUserIDs {
		userID = strings.ToLower(strings.TrimSpace(userID))
		if userID == "" {
			continue
		}
		if !visibilityUserIDPattern.MatchString(userID) {
			return nil, "", fmt.Errorf("visibility_user_id %q must be a 24-character XHS user ID", userID)
		}
		if seenUserIDs[userID] {
			continue
		}
		seenUserIDs[userID] = true
		userIDs = append(userIDs, userID)
	}
	_, custom := customVisibilityLabels[visibility]
	totalUsers := len(users) + len(userIDs)
	if custom && totalUsers == 0 {
		return nil, "", errors.New("visibility_users or visibility_user_ids is required for include/exclude visibility")
	}
	if custom && totalUsers > 200 {
		return nil, "", errors.New("visibility users and ids must be at most 200")
	}
	if !custom && totalUsers > 0 {
		return nil, "", errors.New("visibility_users and visibility_user_ids are only supported for include/exclude visibility")
	}
	input.VisibilityUsers = users
	input.VisibilityUserIDs = userIDs
	scheduledAt, err := normalizeScheduledAt(input.ScheduledAt, time.Now())
	if err != nil {
		return nil, "", err
	}
	input.ScheduledAt = scheduledAt
	return topics, mediaType, nil
}

const scheduleLayout = "2006-01-02 15:04"

var visibilityUserIDPattern = regexp.MustCompile(`^[0-9a-f]{24}$`)

var chinaLocation = time.FixedZone("Asia/Shanghai", 8*60*60)

var visibilityLabels = map[string]string{
	"public":  "公开可见",
	"private": "仅自己可见",
	"mutual":  "仅互关好友可见",
}

var customVisibilityLabels = map[string]string{
	"include": "只给谁看",
	"exclude": "不给谁看",
}

var videoCoverCrops = map[string]bool{"3:4": true, "4:3": true, "1:1": true}

var imageCoverCrops = map[string]bool{
	"原始": true, "original": true,
	"1:1": true, "3:4": true, "4:3": true, "9:16": true, "16:9": true,
}

func normalizeCoverCrop(value, mediaType string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	if mediaType == "video" {
		if !videoCoverCrops[value] {
			return "", errors.New("video cover_crop must be one of 3:4, 4:3, 1:1")
		}
		return value, nil
	}
	if !imageCoverCrops[value] {
		return "", errors.New("image cover_crop must be one of 原始, 1:1, 3:4, 4:3, 9:16, 16:9")
	}
	if value == "original" {
		return "原始", nil
	}
	return value, nil
}

func normalizeVisibility(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return "public", nil
	}
	for code, label := range visibilityLabels {
		if value == code || value == label {
			return code, nil
		}
	}
	for code, label := range customVisibilityLabels {
		if value == code || value == label {
			return code, nil
		}
	}
	return "", fmt.Errorf("visibility must be one of public, private, mutual, include, exclude")
}

func normalizeScheduledAt(value string, now time.Time) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	now = now.In(chinaLocation)
	var (
		parsed time.Time
		err    error
	)
	for _, layout := range []string{scheduleLayout, "2006-01-02 15:04:05", time.RFC3339} {
		parsed, err = time.ParseInLocation(layout, value, chinaLocation)
		if err == nil {
			break
		}
	}
	if err != nil {
		return "", errors.New("scheduled_at must be YYYY-MM-DD HH:MM or RFC3339")
	}
	parsed = parsed.In(chinaLocation)
	if parsed.Before(now.Add(time.Hour)) {
		return "", errors.New("scheduled_at must be at least one hour in the future")
	}
	if parsed.After(now.Add(14 * 24 * time.Hour)) {
		return "", errors.New("scheduled_at must be within 14 days")
	}
	return parsed.Format(scheduleLayout), nil
}

func buildBody(description string, topics []string) string {
	description = strings.TrimSpace(description)
	parts := make([]string, 0, len(topics))
	for _, topic := range topics {
		parts = append(parts, "#"+topic)
	}
	if description == "" {
		description = ""
	}
	if len(parts) > 0 {
		if description != "" {
			description += "\n"
		}
		description += strings.Join(parts, " ")
	}
	return description
}

func regularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func failed(err error) (rpaflow.Result, error) {
	return rpaflow.Result{Status: rpaflow.StatusFailed}, err
}
