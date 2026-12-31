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

	"github.com/darkerjoe/lionrpa-workflows/xiaohongshu/notes/crawl"
	"github.com/darkerjoe/lionrpa-workflows/xiaohongshu/notes/publish"
	coreconfig "github.com/darkerjoe/lionrpa/config"
)

// File is the Xiaohongshu workflow configuration.
type File struct {
	Crawl   CrawlConfig   `json:"crawl"`
	Publish PublishConfig `json:"publish"`
}

// PublishConfig configures xiaohongshu.notes.publish.
type PublishConfig struct {
	ChannelName       string              `json:"channel"`
	HomeURL           string              `json:"home_url"`
	PublishURL        string              `json:"publish_url"`
	NotesURL          string              `json:"notes_url"`
	LoginURL          string              `json:"login_url"`
	VideoInput        string              `json:"video_input"`
	TitleSelector     string              `json:"title_selector"`
	BodySelector      string              `json:"body_selector"`
	PublishButtonText string              `json:"publish_button_text"`
	NoteCardSelector  string              `json:"note_card_selector"`
	NoteTitleSelector string              `json:"note_title_selector"`
	NoteURLBase       string              `json:"note_url_base"`
	UITimeout         coreconfig.Duration `json:"ui_timeout"`
	UploadTimeout     coreconfig.Duration `json:"upload_timeout"`
	LoginWait         coreconfig.Duration `json:"login_wait"`
	BackfillTimeout   coreconfig.Duration `json:"backfill_timeout"`
	PollInterval      coreconfig.Duration `json:"poll_interval"`
	CookiePersistTTL  coreconfig.Duration `json:"cookie_persist_ttl"`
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
			ChannelName:       p.ChannelName,
			HomeURL:           p.HomeURL,
			PublishURL:        p.PublishURL,
			NotesURL:          p.NotesURL,
			LoginURL:          p.LoginURL,
			VideoInput:        p.VideoInput,
			TitleSelector:     p.TitleSelector,
			BodySelector:      p.BodySelector,
			PublishButtonText: p.PublishButtonText,
			NoteCardSelector:  p.NoteCardSelector,
			NoteTitleSelector: p.NoteTitleSelector,
			NoteURLBase:       p.NoteURLBase,
			UITimeout:         coreconfig.Duration(p.UITimeout),
			UploadTimeout:     coreconfig.Duration(p.UploadTimeout),
			LoginWait:         coreconfig.Duration(p.LoginWait),
			BackfillTimeout:   coreconfig.Duration(p.BackfillTimeout),
			PollInterval:      coreconfig.Duration(p.PollInterval),
			CookiePersistTTL:  coreconfig.Duration(p.CookiePersistTTL),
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
		ChannelName:       c.Publish.ChannelName,
		HomeURL:           c.Publish.HomeURL,
		PublishURL:        c.Publish.PublishURL,
		NotesURL:          c.Publish.NotesURL,
		LoginURL:          c.Publish.LoginURL,
		VideoInput:        c.Publish.VideoInput,
		TitleSelector:     c.Publish.TitleSelector,
		BodySelector:      c.Publish.BodySelector,
		PublishButtonText: c.Publish.PublishButtonText,
		NoteCardSelector:  c.Publish.NoteCardSelector,
		NoteTitleSelector: c.Publish.NoteTitleSelector,
		NoteURLBase:       c.Publish.NoteURLBase,
		UITimeout:         c.Publish.UITimeout.Std(),
		UploadTimeout:     c.Publish.UploadTimeout.Std(),
		LoginWait:         c.Publish.LoginWait.Std(),
		BackfillTimeout:   c.Publish.BackfillTimeout.Std(),
		PollInterval:      c.Publish.PollInterval.Std(),
		CookiePersistTTL:  c.Publish.CookiePersistTTL.Std(),
	}
}

// PublishWorkflow builds the configured publish workflow.
func (c File) PublishWorkflow() (*publish.PublishWorkflow, error) {
	return publish.NewWithOptions(c.PublishOptions())
}
