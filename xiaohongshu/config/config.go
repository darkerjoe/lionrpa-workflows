// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: xiaohongshu/config
// +----------------------------------------------------------------------
// Package config loads non-secret Xiaohongshu workflow configuration.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/darkerjoe/lionrpa-workflows/xiaohongshu/notes/comments"
	"github.com/darkerjoe/lionrpa-workflows/xiaohongshu/notes/crawl"
	"github.com/darkerjoe/lionrpa-workflows/xiaohongshu/notes/detail"
	"github.com/darkerjoe/lionrpa-workflows/xiaohongshu/notes/publish"
	"github.com/darkerjoe/lionrpa-workflows/xiaohongshu/notes/search"
	coreconfig "github.com/darkerjoe/lionrpa/config"
)

// File is the Xiaohongshu workflow configuration.
type File struct {
	Crawl    CrawlConfig    `json:"crawl"`
	Publish  PublishConfig  `json:"publish"`
	Search   SearchConfig   `json:"search"`
	Comments CommentsConfig `json:"comments"`
	Detail   DetailConfig   `json:"detail"`
}

// PublishConfig configures xiaohongshu.notes.publish.
type PublishConfig struct {
	ChannelName           string              `json:"channel"`
	HomeURL               string              `json:"home_url"`
	PublishURL            string              `json:"publish_url"`
	ImagePublishURL       string              `json:"image_publish_url"`
	NotesURL              string              `json:"notes_url"`
	LoginURL              string              `json:"login_url"`
	VideoInput            string              `json:"video_input"`
	ImageInput            string              `json:"image_input"`
	MaxImages             int                 `json:"max_images"`
	TitleSelector         string              `json:"title_selector"`
	BodySelector          string              `json:"body_selector"`
	PublishButtonText     string              `json:"publish_button_text"`
	GuideDismissText      string              `json:"guide_dismiss_text"`
	VisibilityControl     string              `json:"visibility_control_selector"`
	VisibilityOption      string              `json:"visibility_option_selector"`
	VisibilityUserSearch  string              `json:"visibility_user_search_selector"`
	VisibilityUserModal   string              `json:"visibility_user_modal_selector"`
	VisibilityUserItem    string              `json:"visibility_user_item_selector"`
	VisibilityUserConfirm string              `json:"visibility_user_confirm_text"`
	ScheduleSwitchText    string              `json:"schedule_switch_text"`
	ScheduleInput         string              `json:"schedule_input_selector"`
	CoverEditSelector     string              `json:"cover_edit_selector"`
	CoverInput            string              `json:"cover_input_selector"`
	CoverDoneText         string              `json:"cover_done_text"`
	CoverModalSelector    string              `json:"cover_modal_selector"`
	ImageEditSelector     string              `json:"image_edit_selector"`
	ImageEditorSelector   string              `json:"image_editor_selector"`
	CropTabText           string              `json:"crop_tab_text"`
	CropRatioSelector     string              `json:"crop_ratio_selector"`
	NoteCardSelector      string              `json:"note_card_selector"`
	NoteTitleSelector     string              `json:"note_title_selector"`
	NoteURLBase           string              `json:"note_url_base"`
	UITimeout             coreconfig.Duration `json:"ui_timeout"`
	UploadTimeout         coreconfig.Duration `json:"upload_timeout"`
	LoginWait             coreconfig.Duration `json:"login_wait"`
	BackfillTimeout       coreconfig.Duration `json:"backfill_timeout"`
	PollInterval          coreconfig.Duration `json:"poll_interval"`
	CookiePersistTTL      coreconfig.Duration `json:"cookie_persist_ttl"`
}

// SearchConfig configures xiaohongshu.notes.search.
type SearchConfig struct {
	ChannelName        string              `json:"channel"`
	SearchURL          string              `json:"search_url"`
	CardSelector       string              `json:"card_selector"`
	TitleSelector      string              `json:"title_selector"`
	AuthorNameSelector string              `json:"author_name_selector"`
	AuthorLinkSelector string              `json:"author_link_selector"`
	TimeSelector       string              `json:"time_selector"`
	LikeSelector       string              `json:"like_selector"`
	CoverSelector      string              `json:"cover_selector"`
	LinkSelector       string              `json:"link_selector"`
	VideoMarker        string              `json:"video_marker_selector"`
	NoteURLBase        string              `json:"note_url_base"`
	AuthorURLBase      string              `json:"author_url_base"`
	UITimeout          coreconfig.Duration `json:"ui_timeout"`
	PollInterval       coreconfig.Duration `json:"poll_interval"`
	ScrollWait         coreconfig.Duration `json:"scroll_wait"`
	MaxScrolls         int                 `json:"max_scrolls"`
	CookiePersistTTL   coreconfig.Duration `json:"cookie_persist_ttl"`
	DefaultMaxItems    int                 `json:"default_max_items"`
	MaxAllowedItems    int                 `json:"max_allowed_items"`
}

// CommentsConfig configures xiaohongshu.notes.comments.
type CommentsConfig struct {
	ChannelName         string              `json:"channel"`
	TitleSelector       string              `json:"title_selector"`
	DescriptionSelector string              `json:"description_selector"`
	CommentsSelector    string              `json:"comments_selector"`
	ParentSelector      string              `json:"parent_selector"`
	CommentSelector     string              `json:"comment_selector"`
	SubCommentSelector  string              `json:"sub_comment_selector"`
	AuthorSelector      string              `json:"author_selector"`
	AuthorIDSelector    string              `json:"author_id_selector"`
	ContentSelector     string              `json:"content_selector"`
	LikesSelector       string              `json:"likes_selector"`
	DateSelector        string              `json:"date_selector"`
	LocationSelector    string              `json:"location_selector"`
	AuthorTagSelector   string              `json:"author_tag_selector"`
	ShowMoreSelector    string              `json:"show_more_selector"`
	ScrollContainer     string              `json:"scroll_container_selector"`
	UITimeout           coreconfig.Duration `json:"ui_timeout"`
	PollInterval        coreconfig.Duration `json:"poll_interval"`
	ScrollWait          coreconfig.Duration `json:"scroll_wait"`
	ShowMoreRounds      int                 `json:"show_more_rounds"`
	MaxScrolls          int                 `json:"max_scrolls"`
	CookiePersistTTL    coreconfig.Duration `json:"cookie_persist_ttl"`
	DefaultMaxComments  int                 `json:"default_max_comments"`
	MaxAllowedComments  int                 `json:"max_allowed_comments"`
}

// DetailConfig configures xiaohongshu.notes.detail.
type DetailConfig struct {
	ChannelName         string              `json:"channel"`
	TitleSelector       string              `json:"title_selector"`
	DescriptionSelector string              `json:"description_selector"`
	UITimeout           coreconfig.Duration `json:"ui_timeout"`
	PollInterval        coreconfig.Duration `json:"poll_interval"`
	CookiePersistTTL    coreconfig.Duration `json:"cookie_persist_ttl"`
}

// CrawlConfig configures xiaohongshu.notes.crawl.
type CrawlConfig struct {
	ChannelName         string              `json:"channel"`
	HomeURL             string              `json:"home_url"`
	NotesURL            string              `json:"notes_url"`
	LoginURL            string              `json:"login_url"`
	ProfileNameSelector string              `json:"profile_name_selector"`
	ProfileDescSelector string              `json:"profile_desc_selector"`
	ProfileStatSelector string              `json:"profile_stat_selector"`
	NoteCardSelector    string              `json:"note_card_selector"`
	NoteTitleSelector   string              `json:"note_title_selector"`
	NoteTimeSelector    string              `json:"note_time_selector"`
	NoteStatSelector    string              `json:"note_stat_selector"`
	NoteCoverSelector   string              `json:"note_cover_selector"`
	NotePlaySelector    string              `json:"note_play_selector"`
	NoteListScroller    string              `json:"note_list_scroller"`
	NoteURLBase         string              `json:"note_url_base"`
	UITimeout           coreconfig.Duration `json:"ui_timeout"`
	LoginWait           coreconfig.Duration `json:"login_wait"`
	PollInterval        coreconfig.Duration `json:"poll_interval"`
	ScrollWait          coreconfig.Duration `json:"scroll_wait"`
	MaxScrolls          int                 `json:"max_scrolls"`
	CookiePersistTTL    coreconfig.Duration `json:"cookie_persist_ttl"`
	DefaultMaxItems     int                 `json:"default_max_items"`
	MaxAllowedItems     int                 `json:"max_allowed_items"`
}

// Default returns built-in non-secret settings.
func Default() File {
	d := crawl.DefaultOptions()
	p := publish.DefaultOptions()
	s := search.DefaultOptions()
	cm := comments.DefaultOptions()
	dt := detail.DefaultOptions()
	return File{
		Crawl: CrawlConfig{
			ChannelName:         d.ChannelName,
			HomeURL:             d.HomeURL,
			NotesURL:            d.NotesURL,
			LoginURL:            d.LoginURL,
			ProfileNameSelector: d.ProfileNameSelector,
			ProfileDescSelector: d.ProfileDescSelector,
			ProfileStatSelector: d.ProfileStatSelector,
			NoteCardSelector:    d.NoteCardSelector,
			NoteTitleSelector:   d.NoteTitleSelector,
			NoteTimeSelector:    d.NoteTimeSelector,
			NoteStatSelector:    d.NoteStatSelector,
			NoteCoverSelector:   d.NoteCoverSelector,
			NotePlaySelector:    d.NotePlaySelector,
			NoteListScroller:    d.NoteListScroller,
			NoteURLBase:         d.NoteURLBase,
			UITimeout:           coreconfig.Duration(d.UITimeout),
			LoginWait:           coreconfig.Duration(d.LoginWait),
			PollInterval:        coreconfig.Duration(d.PollInterval),
			ScrollWait:          coreconfig.Duration(d.ScrollWait),
			MaxScrolls:          d.MaxScrolls,
			CookiePersistTTL:    coreconfig.Duration(d.CookiePersistTTL),
			DefaultMaxItems:     d.DefaultMaxItems,
			MaxAllowedItems:     d.MaxAllowedItems,
		},
		Publish: PublishConfig{
			ChannelName:           p.ChannelName,
			HomeURL:               p.HomeURL,
			PublishURL:            p.PublishURL,
			ImagePublishURL:       p.ImagePublishURL,
			NotesURL:              p.NotesURL,
			LoginURL:              p.LoginURL,
			VideoInput:            p.VideoInput,
			ImageInput:            p.ImageInput,
			MaxImages:             p.MaxImages,
			TitleSelector:         p.TitleSelector,
			BodySelector:          p.BodySelector,
			PublishButtonText:     p.PublishButtonText,
			GuideDismissText:      p.GuideDismissText,
			VisibilityControl:     p.VisibilityControl,
			VisibilityOption:      p.VisibilityOption,
			VisibilityUserSearch:  p.VisibilityUserSearch,
			VisibilityUserModal:   p.VisibilityUserModal,
			VisibilityUserItem:    p.VisibilityUserItem,
			VisibilityUserConfirm: p.VisibilityUserConfirm,
			ScheduleSwitchText:    p.ScheduleSwitchText,
			ScheduleInput:         p.ScheduleInput,
			CoverEditSelector:     p.CoverEditSelector,
			CoverInput:            p.CoverInput,
			CoverDoneText:         p.CoverDoneText,
			CoverModalSelector:    p.CoverModalSelector,
			ImageEditSelector:     p.ImageEditSelector,
			ImageEditorSelector:   p.ImageEditorSelector,
			CropTabText:           p.CropTabText,
			CropRatioSelector:     p.CropRatioSelector,
			NoteCardSelector:      p.NoteCardSelector,
			NoteTitleSelector:     p.NoteTitleSelector,
			NoteURLBase:           p.NoteURLBase,
			UITimeout:             coreconfig.Duration(p.UITimeout),
			UploadTimeout:         coreconfig.Duration(p.UploadTimeout),
			LoginWait:             coreconfig.Duration(p.LoginWait),
			BackfillTimeout:       coreconfig.Duration(p.BackfillTimeout),
			PollInterval:          coreconfig.Duration(p.PollInterval),
			CookiePersistTTL:      coreconfig.Duration(p.CookiePersistTTL),
		},
		Search: SearchConfig{
			ChannelName:        s.ChannelName,
			SearchURL:          s.SearchURL,
			CardSelector:       s.CardSelector,
			TitleSelector:      s.TitleSelector,
			AuthorNameSelector: s.AuthorNameSelector,
			AuthorLinkSelector: s.AuthorLinkSelector,
			TimeSelector:       s.TimeSelector,
			LikeSelector:       s.LikeSelector,
			CoverSelector:      s.CoverSelector,
			LinkSelector:       s.LinkSelector,
			VideoMarker:        s.VideoMarker,
			NoteURLBase:        s.NoteURLBase,
			AuthorURLBase:      s.AuthorURLBase,
			UITimeout:          coreconfig.Duration(s.UITimeout),
			PollInterval:       coreconfig.Duration(s.PollInterval),
			ScrollWait:         coreconfig.Duration(s.ScrollWait),
			MaxScrolls:         s.MaxScrolls,
			CookiePersistTTL:   coreconfig.Duration(s.CookiePersistTTL),
			DefaultMaxItems:    s.DefaultMaxItems,
			MaxAllowedItems:    s.MaxAllowedItems,
		},
		Comments: CommentsConfig{
			ChannelName:         cm.ChannelName,
			TitleSelector:       cm.TitleSelector,
			DescriptionSelector: cm.DescriptionSelector,
			CommentsSelector:    cm.CommentsSelector,
			ParentSelector:      cm.ParentSelector,
			CommentSelector:     cm.CommentSelector,
			SubCommentSelector:  cm.SubCommentSelector,
			AuthorSelector:      cm.AuthorSelector,
			AuthorIDSelector:    cm.AuthorIDSelector,
			ContentSelector:     cm.ContentSelector,
			LikesSelector:       cm.LikesSelector,
			DateSelector:        cm.DateSelector,
			LocationSelector:    cm.LocationSelector,
			AuthorTagSelector:   cm.AuthorTagSelector,
			ShowMoreSelector:    cm.ShowMoreSelector,
			ScrollContainer:     cm.ScrollContainer,
			UITimeout:           coreconfig.Duration(cm.UITimeout),
			PollInterval:        coreconfig.Duration(cm.PollInterval),
			ScrollWait:          coreconfig.Duration(cm.ScrollWait),
			ShowMoreRounds:      cm.ShowMoreRounds,
			MaxScrolls:          cm.MaxScrolls,
			CookiePersistTTL:    coreconfig.Duration(cm.CookiePersistTTL),
			DefaultMaxComments:  cm.DefaultMaxComments,
			MaxAllowedComments:  cm.MaxAllowedComments,
		},
		Detail: DetailConfig{
			ChannelName:         dt.ChannelName,
			TitleSelector:       dt.TitleSelector,
			DescriptionSelector: dt.DescriptionSelector,
			UITimeout:           coreconfig.Duration(dt.UITimeout),
			PollInterval:        coreconfig.Duration(dt.PollInterval),
			CookiePersistTTL:    coreconfig.Duration(dt.CookiePersistTTL),
		},
	}
}

// LoadFile reads, parses and validates a Xiaohongshu workflow config file.
func LoadFile(path string) (File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return File{}, fmt.Errorf("xiaohongshu config: read %s: %w", path, err)
	}
	cfg, err := Load(data)
	if err != nil {
		return File{}, fmt.Errorf("xiaohongshu config: %s: %w", path, err)
	}
	return cfg, nil
}

// Load parses and validates a Xiaohongshu workflow configuration document.
func Load(data []byte) (File, error) {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	cfg := Default()
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return File{}, fmt.Errorf("xiaohongshu config: decode: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return File{}, errors.New("xiaohongshu config: unexpected trailing JSON value")
		}
		return File{}, fmt.Errorf("xiaohongshu config: decode trailing JSON: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return File{}, err
	}
	return cfg, nil
}

// Validate builds workflow options and rejects invalid values.
func (c File) Validate() error {
	if _, err := crawl.NewWithOptions(c.CrawlOptions()); err != nil {
		return err
	}
	if _, err := publish.NewWithOptions(c.PublishOptions()); err != nil {
		return err
	}
	if _, err := search.NewWithOptions(c.SearchOptions()); err != nil {
		return err
	}
	if _, err := comments.NewWithOptions(c.CommentsOptions()); err != nil {
		return err
	}
	if _, err := detail.NewWithOptions(c.DetailOptions()); err != nil {
		return err
	}
	return nil
}

// CrawlOptions converts the crawl section to workflow options.
func (c File) CrawlOptions() crawl.Options {
	return crawl.Options{
		ChannelName:         c.Crawl.ChannelName,
		HomeURL:             c.Crawl.HomeURL,
		NotesURL:            c.Crawl.NotesURL,
		LoginURL:            c.Crawl.LoginURL,
		ProfileNameSelector: c.Crawl.ProfileNameSelector,
		ProfileDescSelector: c.Crawl.ProfileDescSelector,
		ProfileStatSelector: c.Crawl.ProfileStatSelector,
		NoteCardSelector:    c.Crawl.NoteCardSelector,
		NoteTitleSelector:   c.Crawl.NoteTitleSelector,
		NoteTimeSelector:    c.Crawl.NoteTimeSelector,
		NoteStatSelector:    c.Crawl.NoteStatSelector,
		NoteCoverSelector:   c.Crawl.NoteCoverSelector,
		NotePlaySelector:    c.Crawl.NotePlaySelector,
		NoteListScroller:    c.Crawl.NoteListScroller,
		NoteURLBase:         c.Crawl.NoteURLBase,
		UITimeout:           c.Crawl.UITimeout.Std(),
		LoginWait:           c.Crawl.LoginWait.Std(),
		PollInterval:        c.Crawl.PollInterval.Std(),
		ScrollWait:          c.Crawl.ScrollWait.Std(),
		MaxScrolls:          c.Crawl.MaxScrolls,
		CookiePersistTTL:    c.Crawl.CookiePersistTTL.Std(),
		DefaultMaxItems:     c.Crawl.DefaultMaxItems,
		MaxAllowedItems:     c.Crawl.MaxAllowedItems,
	}
}

// CrawlWorkflow builds the configured crawl workflow.
func (c File) CrawlWorkflow() (*crawl.CrawlWorkflow, error) {
	return crawl.NewWithOptions(c.CrawlOptions())
}

// PublishOptions converts the publish section to workflow options.
func (c File) PublishOptions() publish.Options {
	return publish.Options{
		ChannelName:           c.Publish.ChannelName,
		HomeURL:               c.Publish.HomeURL,
		PublishURL:            c.Publish.PublishURL,
		ImagePublishURL:       c.Publish.ImagePublishURL,
		NotesURL:              c.Publish.NotesURL,
		LoginURL:              c.Publish.LoginURL,
		VideoInput:            c.Publish.VideoInput,
		ImageInput:            c.Publish.ImageInput,
		MaxImages:             c.Publish.MaxImages,
		TitleSelector:         c.Publish.TitleSelector,
		BodySelector:          c.Publish.BodySelector,
		PublishButtonText:     c.Publish.PublishButtonText,
		GuideDismissText:      c.Publish.GuideDismissText,
		VisibilityControl:     c.Publish.VisibilityControl,
		VisibilityOption:      c.Publish.VisibilityOption,
		VisibilityUserSearch:  c.Publish.VisibilityUserSearch,
		VisibilityUserModal:   c.Publish.VisibilityUserModal,
		VisibilityUserItem:    c.Publish.VisibilityUserItem,
		VisibilityUserConfirm: c.Publish.VisibilityUserConfirm,
		ScheduleSwitchText:    c.Publish.ScheduleSwitchText,
		ScheduleInput:         c.Publish.ScheduleInput,
		CoverEditSelector:     c.Publish.CoverEditSelector,
		CoverInput:            c.Publish.CoverInput,
		CoverDoneText:         c.Publish.CoverDoneText,
		CoverModalSelector:    c.Publish.CoverModalSelector,
		ImageEditSelector:     c.Publish.ImageEditSelector,
		ImageEditorSelector:   c.Publish.ImageEditorSelector,
		CropTabText:           c.Publish.CropTabText,
		CropRatioSelector:     c.Publish.CropRatioSelector,
		NoteCardSelector:      c.Publish.NoteCardSelector,
		NoteTitleSelector:     c.Publish.NoteTitleSelector,
		NoteURLBase:           c.Publish.NoteURLBase,
		UITimeout:             c.Publish.UITimeout.Std(),
		UploadTimeout:         c.Publish.UploadTimeout.Std(),
		LoginWait:             c.Publish.LoginWait.Std(),
		BackfillTimeout:       c.Publish.BackfillTimeout.Std(),
		PollInterval:          c.Publish.PollInterval.Std(),
		CookiePersistTTL:      c.Publish.CookiePersistTTL.Std(),
	}
}

// PublishWorkflow builds the configured publish workflow.
func (c File) PublishWorkflow() (*publish.PublishWorkflow, error) {
	return publish.NewWithOptions(c.PublishOptions())
}

// SearchOptions converts the search section to workflow options.
func (c File) SearchOptions() search.Options {
	return search.Options{
		ChannelName:        c.Search.ChannelName,
		SearchURL:          c.Search.SearchURL,
		CardSelector:       c.Search.CardSelector,
		TitleSelector:      c.Search.TitleSelector,
		AuthorNameSelector: c.Search.AuthorNameSelector,
		AuthorLinkSelector: c.Search.AuthorLinkSelector,
		TimeSelector:       c.Search.TimeSelector,
		LikeSelector:       c.Search.LikeSelector,
		CoverSelector:      c.Search.CoverSelector,
		LinkSelector:       c.Search.LinkSelector,
		VideoMarker:        c.Search.VideoMarker,
		NoteURLBase:        c.Search.NoteURLBase,
		AuthorURLBase:      c.Search.AuthorURLBase,
		UITimeout:          c.Search.UITimeout.Std(),
		PollInterval:       c.Search.PollInterval.Std(),
		ScrollWait:         c.Search.ScrollWait.Std(),
		MaxScrolls:         c.Search.MaxScrolls,
		CookiePersistTTL:   c.Search.CookiePersistTTL.Std(),
		DefaultMaxItems:    c.Search.DefaultMaxItems,
		MaxAllowedItems:    c.Search.MaxAllowedItems,
	}
}

// SearchWorkflow builds the configured public search workflow.
func (c File) SearchWorkflow() (*search.SearchWorkflow, error) {
	return search.NewWithOptions(c.SearchOptions())
}

// CommentsOptions converts the comments section to workflow options.
func (c File) CommentsOptions() comments.Options {
	return comments.Options{
		ChannelName:         c.Comments.ChannelName,
		TitleSelector:       c.Comments.TitleSelector,
		DescriptionSelector: c.Comments.DescriptionSelector,
		CommentsSelector:    c.Comments.CommentsSelector,
		ParentSelector:      c.Comments.ParentSelector,
		CommentSelector:     c.Comments.CommentSelector,
		SubCommentSelector:  c.Comments.SubCommentSelector,
		AuthorSelector:      c.Comments.AuthorSelector,
		AuthorIDSelector:    c.Comments.AuthorIDSelector,
		ContentSelector:     c.Comments.ContentSelector,
		LikesSelector:       c.Comments.LikesSelector,
		DateSelector:        c.Comments.DateSelector,
		LocationSelector:    c.Comments.LocationSelector,
		AuthorTagSelector:   c.Comments.AuthorTagSelector,
		ShowMoreSelector:    c.Comments.ShowMoreSelector,
		ScrollContainer:     c.Comments.ScrollContainer,
		UITimeout:           c.Comments.UITimeout.Std(),
		PollInterval:        c.Comments.PollInterval.Std(),
		ScrollWait:          c.Comments.ScrollWait.Std(),
		ShowMoreRounds:      c.Comments.ShowMoreRounds,
		MaxScrolls:          c.Comments.MaxScrolls,
		CookiePersistTTL:    c.Comments.CookiePersistTTL.Std(),
		DefaultMaxComments:  c.Comments.DefaultMaxComments,
		MaxAllowedComments:  c.Comments.MaxAllowedComments,
	}
}

// CommentsWorkflow builds the configured public comment workflow.
func (c File) CommentsWorkflow() (*comments.CommentsWorkflow, error) {
	return comments.NewWithOptions(c.CommentsOptions())
}

// DetailOptions converts the detail section to workflow options.
func (c File) DetailOptions() detail.Options {
	return detail.Options{
		ChannelName:         c.Detail.ChannelName,
		TitleSelector:       c.Detail.TitleSelector,
		DescriptionSelector: c.Detail.DescriptionSelector,
		UITimeout:           c.Detail.UITimeout.Std(),
		PollInterval:        c.Detail.PollInterval.Std(),
		CookiePersistTTL:    c.Detail.CookiePersistTTL.Std(),
	}
}

// DetailWorkflow builds the configured public note detail workflow.
func (c File) DetailWorkflow() (*detail.DetailWorkflow, error) {
	return detail.NewWithOptions(c.DetailOptions())
}
