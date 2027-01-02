// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/config
// +----------------------------------------------------------------------
// Package config loads non-secret WeChat workflow configuration.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/darkerjoe/lionrpa-workflows/wechat/store"
	"github.com/darkerjoe/lionrpa-workflows/wechat/videos/crawl"
	"github.com/darkerjoe/lionrpa-workflows/wechat/videos/login"
	"github.com/darkerjoe/lionrpa-workflows/wechat/videos/publish"
	coreconfig "github.com/darkerjoe/lionrpa/config"
)

// File is the WeChat workflow configuration. Missing fields use workflow
// defaults; unknown fields and invalid values are rejected.
type File struct {
	Publish PublishConfig `json:"publish"`
	Crawl   CrawlConfig   `json:"crawl"`
	Login   LoginConfig   `json:"login"`
	Store   StoreConfig   `json:"store"`
}

// PublishConfig configures wechat.videos.publish.
type PublishConfig struct {
	ChannelName          string              `json:"channel"`
	HomeURL              string              `json:"home_url"`
	LoginURL             string              `json:"login_url"`
	ShadowHost           string              `json:"shadow_host"`
	VideoInput           string              `json:"video_input"`
	CoverInput           string              `json:"cover_input"`
	TitleInput           string              `json:"title_input"`
	DescriptionArea      string              `json:"description_area"`
	ContentListPath      string              `json:"content_list_path"`
	ShortLinkPath        string              `json:"short_link_path"`
	BackfillPageSize     int                 `json:"backfill_page_size"`
	PlatformPathContains string              `json:"platform_path_contains"`
	LoginPathContains    string              `json:"login_path_contains"`
	CreatePathContains   string              `json:"create_path_contains"`
	ListPathContains     string              `json:"list_path_contains"`
	LoginButtonSelector  string              `json:"login_button_selector"`
	LoginButtonText      string              `json:"login_button_text"`
	CreateButtonText     string              `json:"create_button_text"`
	PublishButtonText    string              `json:"publish_button_text"`
	CoverEditButtonText  string              `json:"cover_edit_button_text"`
	ConfirmButtonText    string              `json:"confirm_button_text"`
	ButtonSelector       string              `json:"button_selector"`
	TextSelector         string              `json:"text_selector"`
	LoginWait            coreconfig.Duration `json:"login_wait"`
	UploadTimeout        coreconfig.Duration `json:"upload_timeout"`
	UITimeout            coreconfig.Duration `json:"ui_timeout"`
	PublishTimeout       coreconfig.Duration `json:"publish_timeout"`
	BackfillTimeout      coreconfig.Duration `json:"backfill_timeout"`
	BackfillStable       coreconfig.Duration `json:"backfill_stable"`
	CoverWait            coreconfig.Duration `json:"cover_wait"`
	PollInterval         coreconfig.Duration `json:"poll_interval"`
}

// CrawlConfig configures wechat.videos.crawl.
type CrawlConfig struct {
	ChannelName           string              `json:"channel"`
	ContentURL            string              `json:"content_url"`
	ContentListPath       string              `json:"content_list_path"`
	CommentListPath       string              `json:"comment_list_path"`
	ShortLinkPath         string              `json:"short_link_path"`
	ProfileURL            string              `json:"profile_url"`
	LoginURL              string              `json:"login_url"`
	ShadowHost            string              `json:"shadow_host"`
	ProfileNameSelector   string              `json:"profile_name_selector"`
	ProfileIDSelector     string              `json:"profile_id_selector"`
	ProfileAvatarSelector string              `json:"profile_avatar_selector"`
	ProfileMetricSelector string              `json:"profile_metric_selector"`
	ProfileVideoLabel     string              `json:"profile_video_label"`
	ProfileFollowersLabel string              `json:"profile_followers_label"`
	ItemSelector          string              `json:"item_selector"`
	TitleSelector         string              `json:"title_selector"`
	PlatformIDAttribute   string              `json:"platform_id_attribute"`
	StatusAttribute       string              `json:"status_attribute"`
	PublishedAtAttribute  string              `json:"published_at_attribute"`
	LinkSelector          string              `json:"link_selector"`
	ImageSelector         string              `json:"image_selector"`
	MetricSelector        string              `json:"metric_selector"`
	MetricNameAttribute   string              `json:"metric_name_attribute"`
	MetricValueAttribute  string              `json:"metric_value_attribute"`
	PlatformPathContains  string              `json:"platform_path_contains"`
	LoginPathContains     string              `json:"login_path_contains"`
	UITimeout             coreconfig.Duration `json:"ui_timeout"`
	LoginWait             coreconfig.Duration `json:"login_wait"`
	PollInterval          coreconfig.Duration `json:"poll_interval"`
	DefaultMaxItems       int                 `json:"default_max_items"`
	MaxAllowedItems       int                 `json:"max_allowed_items"`
	PostPageSize          int                 `json:"post_page_size"`
	MaxPages              int                 `json:"max_pages"`
}

// LoginConfig configures wechat.videos.login.
type LoginConfig struct {
	ChannelName          string              `json:"channel"`
	HomeURL              string              `json:"home_url"`
	LoginURL             string              `json:"login_url"`
	ShadowHost           string              `json:"shadow_host"`
	LoginButtonSelector  string              `json:"login_button_selector"`
	LoginButtonText      string              `json:"login_button_text"`
	PlatformPathContains string              `json:"platform_path_contains"`
	LoginPathContains    string              `json:"login_path_contains"`
	UITimeout            coreconfig.Duration `json:"ui_timeout"`
	LoginWait            coreconfig.Duration `json:"login_wait"`
	PollInterval         coreconfig.Duration `json:"poll_interval"`
}

// StoreConfig configures the WeChat Store data workflows.
type StoreConfig struct {
	ChannelName      string                    `json:"channel"`
	ShadowHost       string                    `json:"shadow_host"`
	UITimeout        coreconfig.Duration       `json:"ui_timeout"`
	LoginWait        coreconfig.Duration       `json:"login_wait"`
	PollInterval     coreconfig.Duration       `json:"poll_interval"`
	CookiePersistTTL coreconfig.Duration       `json:"cookie_persist_ttl"`
	Leaders          StoreLeadersConfig        `json:"leaders"`
	LeaderProducts   StoreLeaderProductsConfig `json:"leader_products"`
	Merchants        StoreMerchantsConfig      `json:"merchants"`
	Accounts         StoreAccountsConfig       `json:"accounts"`
}

// StoreLeadersConfig configures wechat.leaders.crawl.
type StoreLeadersConfig struct {
	LoginURL       string `json:"login_url"`
	DataURL        string `json:"data_url"`
	PeriodTabLabel string `json:"period_tab_label"`
	LoginCookie    string `json:"login_cookie"`
}

// StoreLeaderProductsConfig configures wechat.leader_products.crawl.
type StoreLeaderProductsConfig struct {
	LoginURL         string `json:"login_url"`
	DataURL          string `json:"data_url"`
	SupplyTabLabel   string `json:"supply_tab_label"`
	LoginCookie      string `json:"login_cookie"`
	ListPath         string `json:"list_path"`
	ExclusiveSource  int    `json:"exclusive_source"`
	CredentialCookie string `json:"credential_cookie"`
	CredentialHeader string `json:"credential_header"`
	MaxPages         int    `json:"max_pages"`
	DefaultMaxItems  int    `json:"default_max_items"`
	MaxAllowedItems  int    `json:"max_allowed_items"`
}

// StoreMerchantsConfig configures wechat.merchants.crawl.
type StoreMerchantsConfig struct {
	LoginURL      string              `json:"login_url"`
	HomeURL       string              `json:"home_url"`
	ProfileURL    string              `json:"profile_url"`
	BasicInfoURL  string              `json:"basic_info_url"`
	GoodsURL      string              `json:"goods_url"`
	LoginCookie   string              `json:"login_cookie"`
	GoodsPageSize int                 `json:"goods_page_size"`
	MaxGoodsPages int                 `json:"max_goods_pages"`
	GoodsSettle   coreconfig.Duration `json:"goods_settle"`
}

// StoreAccountsConfig configures wechat.store.accounts.
type StoreAccountsConfig struct {
	LoginURL         string `json:"login_url"`
	HomeURL          string `json:"home_url"`
	LoginCookie      string `json:"login_cookie"`
	SwitchListPath   string `json:"switch_list_path"`
	CredentialCookie string `json:"credential_cookie"`
	CredentialHeader string `json:"credential_header"`
}

// Default returns the effective default configuration.
func Default() File {
	publishDefaults := publish.DefaultOptions()
	crawlDefaults := crawl.DefaultOptions()
	loginDefaults := login.DefaultOptions()
	commonStoreDefaults := store.DefaultCommonOptions()
	leadersDefaults := store.DefaultLeadersOptions()
	leaderProductsDefaults := store.DefaultLeaderProductsOptions()
	merchantDefaults := store.DefaultMerchantsOptions()
	accountDefaults := store.DefaultAccountsOptions()
	return File{
		Publish: PublishConfig{
			ChannelName:          publishDefaults.ChannelName,
			HomeURL:              publishDefaults.HomeURL,
			LoginURL:             publishDefaults.LoginURL,
			ShadowHost:           publishDefaults.ShadowHost,
			VideoInput:           publishDefaults.VideoInput,
			CoverInput:           publishDefaults.CoverInput,
			TitleInput:           publishDefaults.TitleInput,
			DescriptionArea:      publishDefaults.DescriptionArea,
			ContentListPath:      publishDefaults.ContentListPath,
			ShortLinkPath:        publishDefaults.ShortLinkPath,
			BackfillPageSize:     publishDefaults.BackfillPageSize,
			PlatformPathContains: publishDefaults.PlatformPathContains,
			LoginPathContains:    publishDefaults.LoginPathContains,
			CreatePathContains:   publishDefaults.CreatePathContains,
			ListPathContains:     publishDefaults.ListPathContains,
			LoginButtonSelector:  publishDefaults.LoginButtonSelector,
			LoginButtonText:      publishDefaults.LoginButtonText,
			CreateButtonText:     publishDefaults.CreateButtonText,
			PublishButtonText:    publishDefaults.PublishButtonText,
			CoverEditButtonText:  publishDefaults.CoverEditButtonText,
			ConfirmButtonText:    publishDefaults.ConfirmButtonText,
			ButtonSelector:       publishDefaults.ButtonSelector,
			TextSelector:         publishDefaults.TextSelector,
			LoginWait:            coreconfig.Duration(publishDefaults.LoginWait),
			UploadTimeout:        coreconfig.Duration(publishDefaults.UploadTimeout),
			UITimeout:            coreconfig.Duration(publishDefaults.UITimeout),
			PublishTimeout:       coreconfig.Duration(publishDefaults.PublishTimeout),
			BackfillTimeout:      coreconfig.Duration(publishDefaults.BackfillTimeout),
			BackfillStable:       coreconfig.Duration(publishDefaults.BackfillStable),
			CoverWait:            coreconfig.Duration(publishDefaults.CoverWait),
			PollInterval:         coreconfig.Duration(publishDefaults.PollInterval),
		},
		Crawl: CrawlConfig{
			ChannelName:           crawlDefaults.ChannelName,
			ContentURL:            crawlDefaults.ContentURL,
			ContentListPath:       crawlDefaults.ContentListPath,
			CommentListPath:       crawlDefaults.CommentListPath,
			ShortLinkPath:         crawlDefaults.ShortLinkPath,
			ProfileURL:            crawlDefaults.ProfileURL,
			LoginURL:              crawlDefaults.LoginURL,
			ShadowHost:            crawlDefaults.ShadowHost,
			ProfileNameSelector:   crawlDefaults.ProfileNameSelector,
			ProfileIDSelector:     crawlDefaults.ProfileIDSelector,
			ProfileAvatarSelector: crawlDefaults.ProfileAvatarSelector,
			ProfileMetricSelector: crawlDefaults.ProfileMetricSelector,
			ProfileVideoLabel:     crawlDefaults.ProfileVideoLabel,
			ProfileFollowersLabel: crawlDefaults.ProfileFollowersLabel,
			ItemSelector:          crawlDefaults.ItemSelector,
			TitleSelector:         crawlDefaults.TitleSelector,
			PlatformIDAttribute:   crawlDefaults.PlatformIDAttribute,
			StatusAttribute:       crawlDefaults.StatusAttribute,
			PublishedAtAttribute:  crawlDefaults.PublishedAtAttribute,
			LinkSelector:          crawlDefaults.LinkSelector,
			ImageSelector:         crawlDefaults.ImageSelector,
			MetricSelector:        crawlDefaults.MetricSelector,
			MetricNameAttribute:   crawlDefaults.MetricNameAttribute,
			MetricValueAttribute:  crawlDefaults.MetricValueAttribute,
			PlatformPathContains:  crawlDefaults.PlatformPathContains,
			LoginPathContains:     crawlDefaults.LoginPathContains,
			UITimeout:             coreconfig.Duration(crawlDefaults.UITimeout),
			LoginWait:             coreconfig.Duration(crawlDefaults.LoginWait),
			PollInterval:          coreconfig.Duration(crawlDefaults.PollInterval),
			DefaultMaxItems:       crawlDefaults.DefaultMaxItems,
			MaxAllowedItems:       crawlDefaults.MaxAllowedItems,
			PostPageSize:          crawlDefaults.PostPageSize,
			MaxPages:              crawlDefaults.MaxPages,
		},
		Login: LoginConfig{
			ChannelName:          loginDefaults.ChannelName,
			HomeURL:              loginDefaults.HomeURL,
			LoginURL:             loginDefaults.LoginURL,
			ShadowHost:           loginDefaults.ShadowHost,
			LoginButtonSelector:  loginDefaults.LoginButtonSelector,
			LoginButtonText:      loginDefaults.LoginButtonText,
			PlatformPathContains: loginDefaults.PlatformPathContains,
			LoginPathContains:    loginDefaults.LoginPathContains,
			UITimeout:            coreconfig.Duration(loginDefaults.UITimeout),
			LoginWait:            coreconfig.Duration(loginDefaults.LoginWait),
			PollInterval:         coreconfig.Duration(loginDefaults.PollInterval),
		},
		Store: StoreConfig{
			ChannelName:      commonStoreDefaults.ChannelName,
			ShadowHost:       commonStoreDefaults.ShadowHost,
			UITimeout:        coreconfig.Duration(commonStoreDefaults.UITimeout),
			LoginWait:        coreconfig.Duration(commonStoreDefaults.LoginWait),
			PollInterval:     coreconfig.Duration(commonStoreDefaults.PollInterval),
			CookiePersistTTL: coreconfig.Duration(commonStoreDefaults.CookiePersistTTL),
			Leaders: StoreLeadersConfig{
				LoginURL:       leadersDefaults.LoginURL,
				DataURL:        leadersDefaults.DataURL,
				PeriodTabLabel: leadersDefaults.PeriodTabLabel,
				LoginCookie:    leadersDefaults.LoginCookie,
			},
			LeaderProducts: StoreLeaderProductsConfig{
				LoginURL:         leaderProductsDefaults.LoginURL,
				DataURL:          leaderProductsDefaults.DataURL,
				SupplyTabLabel:   leaderProductsDefaults.SupplyTabLabel,
				LoginCookie:      leaderProductsDefaults.LoginCookie,
				ListPath:         leaderProductsDefaults.ListPath,
				ExclusiveSource:  leaderProductsDefaults.ExclusiveSource,
				CredentialCookie: leaderProductsDefaults.CredentialCookie,
				CredentialHeader: leaderProductsDefaults.CredentialHeader,
				MaxPages:         leaderProductsDefaults.MaxPages,
				DefaultMaxItems:  leaderProductsDefaults.DefaultMaxItems,
				MaxAllowedItems:  leaderProductsDefaults.MaxAllowedItems,
			},
			Merchants: StoreMerchantsConfig{
				LoginURL:      merchantDefaults.LoginURL,
				HomeURL:       merchantDefaults.HomeURL,
				ProfileURL:    merchantDefaults.ProfileURL,
				BasicInfoURL:  merchantDefaults.BasicInfoURL,
				GoodsURL:      merchantDefaults.GoodsURL,
				LoginCookie:   merchantDefaults.LoginCookie,
				GoodsPageSize: merchantDefaults.GoodsPageSize,
				MaxGoodsPages: merchantDefaults.MaxGoodsPages,
				GoodsSettle:   coreconfig.Duration(merchantDefaults.GoodsSettle),
			},
			Accounts: StoreAccountsConfig{
				LoginURL:         accountDefaults.LoginURL,
				HomeURL:          accountDefaults.HomeURL,
				LoginCookie:      accountDefaults.LoginCookie,
				SwitchListPath:   accountDefaults.SwitchListPath,
				CredentialCookie: accountDefaults.CredentialCookie,
				CredentialHeader: accountDefaults.CredentialHeader,
			},
		},
	}
}

// LoadFile reads, parses and validates a WeChat workflow configuration file.
func LoadFile(path string) (File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return File{}, fmt.Errorf("wechat config: read %s: %w", path, err)
	}
	cfg, err := Load(data)
	if err != nil {
		return File{}, fmt.Errorf("wechat config: %s: %w", path, err)
	}
	return cfg, nil
}

// Load parses and validates a WeChat workflow configuration document. Fields
// omitted from the document keep their default values.
func Load(data []byte) (File, error) {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	cfg := Default()
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return File{}, fmt.Errorf("wechat config: decode: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return File{}, errors.New("wechat config: unexpected trailing JSON value")
		}
		return File{}, fmt.Errorf("wechat config: decode trailing JSON: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return File{}, err
	}
	return cfg, nil
}

// Validate builds all workflow configurations and rejects invalid values.
// Required strings and positive values are checked explicitly so an explicit
// empty/zero value in the file is not silently replaced by a default.
func (c File) Validate() error {
	p := c.Publish
	if p.ChannelName == "" || p.HomeURL == "" || p.LoginURL == "" || p.ShadowHost == "" ||
		p.VideoInput == "" || p.CoverInput == "" || p.TitleInput == "" || p.DescriptionArea == "" ||
		p.PlatformPathContains == "" || p.LoginPathContains == "" || p.CreatePathContains == "" ||
		p.ListPathContains == "" || p.LoginButtonSelector == "" || p.LoginButtonText == "" ||
		p.CreateButtonText == "" || p.PublishButtonText == "" || p.CoverEditButtonText == "" ||
		p.ConfirmButtonText == "" || p.ButtonSelector == "" || p.TextSelector == "" ||
		p.LoginWait <= 0 || p.UploadTimeout <= 0 || p.UITimeout <= 0 || p.PublishTimeout <= 0 ||
		p.BackfillTimeout <= 0 || p.CoverWait <= 0 || p.PollInterval <= 0 {
		return errors.New("wechat config: publish section has empty or non-positive values")
	}
	cr := c.Crawl
	if cr.ChannelName == "" || cr.ContentURL == "" || cr.LoginURL == "" || cr.ShadowHost == "" ||
		cr.ItemSelector == "" || cr.TitleSelector == "" || cr.PlatformIDAttribute == "" ||
		cr.StatusAttribute == "" || cr.PublishedAtAttribute == "" || cr.LinkSelector == "" ||
		cr.ImageSelector == "" || cr.MetricSelector == "" || cr.MetricNameAttribute == "" ||
		cr.MetricValueAttribute == "" || cr.PlatformPathContains == "" || cr.LoginPathContains == "" ||
		cr.UITimeout <= 0 || cr.LoginWait <= 0 || cr.PollInterval <= 0 ||
		cr.DefaultMaxItems <= 0 || cr.MaxAllowedItems <= 0 ||
		cr.DefaultMaxItems > cr.MaxAllowedItems {
		return errors.New("wechat config: crawl section has empty or invalid values")
	}
	l := c.Login
	if l.ChannelName == "" || l.HomeURL == "" || l.LoginURL == "" || l.ShadowHost == "" ||
		l.LoginButtonSelector == "" || l.LoginButtonText == "" ||
		l.PlatformPathContains == "" || l.LoginPathContains == "" ||
		l.UITimeout <= 0 || l.LoginWait <= 0 || l.PollInterval <= 0 {
		return errors.New("wechat config: login section has empty or non-positive values")
	}
	if _, err := publish.NewWithOptions(c.PublishOptions()); err != nil {
		return err
	}
	if _, err := crawl.NewWithOptions(c.CrawlOptions()); err != nil {
		return err
	}
	if _, err := login.NewWithOptions(c.LoginOptions()); err != nil {
		return err
	}
	if _, err := store.NewLeadersWithOptions(c.Store.LeadersOptions()); err != nil {
		return err
	}
	if _, err := store.NewLeaderProductsWithOptions(c.Store.LeaderProductsOptions()); err != nil {
		return err
	}
	if _, err := store.NewMerchantsWithOptions(c.Store.MerchantsOptions()); err != nil {
		return err
	}
	if _, err := store.NewAccountsWithOptions(c.Store.AccountsOptions()); err != nil {
		return err
	}
	return nil
}

// PublishOptions converts the file section to workflow options.
func (c File) PublishOptions() publish.Options {
	return publish.Options{
		ChannelName:          c.Publish.ChannelName,
		HomeURL:              c.Publish.HomeURL,
		LoginURL:             c.Publish.LoginURL,
		ShadowHost:           c.Publish.ShadowHost,
		VideoInput:           c.Publish.VideoInput,
		CoverInput:           c.Publish.CoverInput,
		TitleInput:           c.Publish.TitleInput,
		DescriptionArea:      c.Publish.DescriptionArea,
		ContentListPath:      c.Publish.ContentListPath,
		ShortLinkPath:        c.Publish.ShortLinkPath,
		BackfillPageSize:     c.Publish.BackfillPageSize,
		PlatformPathContains: c.Publish.PlatformPathContains,
		LoginPathContains:    c.Publish.LoginPathContains,
		CreatePathContains:   c.Publish.CreatePathContains,
		ListPathContains:     c.Publish.ListPathContains,
		LoginButtonSelector:  c.Publish.LoginButtonSelector,
		LoginButtonText:      c.Publish.LoginButtonText,
		CreateButtonText:     c.Publish.CreateButtonText,
		PublishButtonText:    c.Publish.PublishButtonText,
		CoverEditButtonText:  c.Publish.CoverEditButtonText,
		ConfirmButtonText:    c.Publish.ConfirmButtonText,
		ButtonSelector:       c.Publish.ButtonSelector,
		TextSelector:         c.Publish.TextSelector,
		LoginWait:            c.Publish.LoginWait.Std(),
		UploadTimeout:        c.Publish.UploadTimeout.Std(),
		UITimeout:            c.Publish.UITimeout.Std(),
		PublishTimeout:       c.Publish.PublishTimeout.Std(),
		BackfillTimeout:      c.Publish.BackfillTimeout.Std(),
		BackfillStable:       c.Publish.BackfillStable.Std(),
		CoverWait:            c.Publish.CoverWait.Std(),
		PollInterval:         c.Publish.PollInterval.Std(),
	}
}

// CrawlOptions converts the file section to workflow options.
func (c File) CrawlOptions() crawl.Options {
	return crawl.Options{
		ChannelName:           c.Crawl.ChannelName,
		ContentURL:            c.Crawl.ContentURL,
		ContentListPath:       c.Crawl.ContentListPath,
		CommentListPath:       c.Crawl.CommentListPath,
		ShortLinkPath:         c.Crawl.ShortLinkPath,
		ProfileURL:            c.Crawl.ProfileURL,
		LoginURL:              c.Crawl.LoginURL,
		ShadowHost:            c.Crawl.ShadowHost,
		ProfileNameSelector:   c.Crawl.ProfileNameSelector,
		ProfileIDSelector:     c.Crawl.ProfileIDSelector,
		ProfileAvatarSelector: c.Crawl.ProfileAvatarSelector,
		ProfileMetricSelector: c.Crawl.ProfileMetricSelector,
		ProfileVideoLabel:     c.Crawl.ProfileVideoLabel,
		ProfileFollowersLabel: c.Crawl.ProfileFollowersLabel,
		ItemSelector:          c.Crawl.ItemSelector,
		TitleSelector:         c.Crawl.TitleSelector,
		PlatformIDAttribute:   c.Crawl.PlatformIDAttribute,
		StatusAttribute:       c.Crawl.StatusAttribute,
		PublishedAtAttribute:  c.Crawl.PublishedAtAttribute,
		LinkSelector:          c.Crawl.LinkSelector,
		ImageSelector:         c.Crawl.ImageSelector,
		MetricSelector:        c.Crawl.MetricSelector,
		MetricNameAttribute:   c.Crawl.MetricNameAttribute,
		MetricValueAttribute:  c.Crawl.MetricValueAttribute,
		PlatformPathContains:  c.Crawl.PlatformPathContains,
		LoginPathContains:     c.Crawl.LoginPathContains,
		UITimeout:             c.Crawl.UITimeout.Std(),
		LoginWait:             c.Crawl.LoginWait.Std(),
		PollInterval:          c.Crawl.PollInterval.Std(),
		DefaultMaxItems:       c.Crawl.DefaultMaxItems,
		MaxAllowedItems:       c.Crawl.MaxAllowedItems,
		PostPageSize:          c.Crawl.PostPageSize,
		MaxPages:              c.Crawl.MaxPages,
	}
}

// CommonOptions converts the shared store section to workflow options.
func (c StoreConfig) CommonOptions() store.CommonOptions {
	return store.CommonOptions{
		ChannelName:      c.ChannelName,
		ShadowHost:       c.ShadowHost,
		UITimeout:        c.UITimeout.Std(),
		LoginWait:        c.LoginWait.Std(),
		PollInterval:     c.PollInterval.Std(),
		CookiePersistTTL: c.CookiePersistTTL.Std(),
	}
}

// LeadersOptions converts the store leaders section to workflow options.
func (c StoreConfig) LeadersOptions() store.LeadersOptions {
	return store.LeadersOptions{
		Common:         c.CommonOptions(),
		LoginURL:       c.Leaders.LoginURL,
		DataURL:        c.Leaders.DataURL,
		PeriodTabLabel: c.Leaders.PeriodTabLabel,
		LoginCookie:    c.Leaders.LoginCookie,
	}
}

// LeaderProductsOptions converts the store leader-products section to workflow options.
func (c StoreConfig) LeaderProductsOptions() store.LeaderProductsOptions {
	return store.LeaderProductsOptions{
		Common:           c.CommonOptions(),
		LoginURL:         c.LeaderProducts.LoginURL,
		DataURL:          c.LeaderProducts.DataURL,
		SupplyTabLabel:   c.LeaderProducts.SupplyTabLabel,
		LoginCookie:      c.LeaderProducts.LoginCookie,
		ListPath:         c.LeaderProducts.ListPath,
		ExclusiveSource:  c.LeaderProducts.ExclusiveSource,
		CredentialCookie: c.LeaderProducts.CredentialCookie,
		CredentialHeader: c.LeaderProducts.CredentialHeader,
		MaxPages:         c.LeaderProducts.MaxPages,
		DefaultMaxItems:  c.LeaderProducts.DefaultMaxItems,
		MaxAllowedItems:  c.LeaderProducts.MaxAllowedItems,
	}
}

// MerchantsOptions converts the store merchants section to workflow options.
func (c StoreConfig) MerchantsOptions() store.MerchantsOptions {
	return store.MerchantsOptions{
		Common:        c.CommonOptions(),
		LoginURL:      c.Merchants.LoginURL,
		HomeURL:       c.Merchants.HomeURL,
		ProfileURL:    c.Merchants.ProfileURL,
		BasicInfoURL:  c.Merchants.BasicInfoURL,
		GoodsURL:      c.Merchants.GoodsURL,
		LoginCookie:   c.Merchants.LoginCookie,
		GoodsPageSize: c.Merchants.GoodsPageSize,
		MaxGoodsPages: c.Merchants.MaxGoodsPages,
		GoodsSettle:   c.Merchants.GoodsSettle.Std(),
	}
}

// AccountsOptions converts the store accounts section to workflow options.
func (c StoreConfig) AccountsOptions() store.AccountsOptions {
	return store.AccountsOptions{
		Common:           c.CommonOptions(),
		LoginURL:         c.Accounts.LoginURL,
		HomeURL:          c.Accounts.HomeURL,
		LoginCookie:      c.Accounts.LoginCookie,
		SwitchListPath:   c.Accounts.SwitchListPath,
		CredentialCookie: c.Accounts.CredentialCookie,
		CredentialHeader: c.Accounts.CredentialHeader,
	}
}

// LoginOptions converts the file section to workflow options.
func (c File) LoginOptions() login.Options {
	return login.Options{
		ChannelName:          c.Login.ChannelName,
		HomeURL:              c.Login.HomeURL,
		LoginURL:             c.Login.LoginURL,
		ShadowHost:           c.Login.ShadowHost,
		LoginButtonSelector:  c.Login.LoginButtonSelector,
		LoginButtonText:      c.Login.LoginButtonText,
		PlatformPathContains: c.Login.PlatformPathContains,
		LoginPathContains:    c.Login.LoginPathContains,
		UITimeout:            c.Login.UITimeout.Std(),
		LoginWait:            c.Login.LoginWait.Std(),
		PollInterval:         c.Login.PollInterval.Std(),
	}
}

// PublishWorkflow builds the publish workflow from the file.
func (c File) PublishWorkflow() (*publish.PublishWorkflow, error) {
	return publish.NewWithOptions(c.PublishOptions())
}

// CrawlWorkflow builds the crawl workflow from the file.
func (c File) CrawlWorkflow() (*crawl.CrawlWorkflow, error) {
	return crawl.NewWithOptions(c.CrawlOptions())
}

// LoginWorkflow builds the login workflow from the file.
func (c File) LoginWorkflow() (*login.LoginWorkflow, error) {
	return login.NewWithOptions(c.LoginOptions())
}

// LeadersWorkflow builds the leader data-center workflow from the file.
func (c File) LeadersWorkflow() (*store.LeadersWorkflow, error) {
	return store.NewLeadersWithOptions(c.Store.LeadersOptions())
}

// LeaderProductsWorkflow builds the target-goods workflow from the file.
func (c File) LeaderProductsWorkflow() (*store.LeaderProductsWorkflow, error) {
	return store.NewLeaderProductsWithOptions(c.Store.LeaderProductsOptions())
}

// MerchantsWorkflow builds the merchant workflow from the file.
func (c File) MerchantsWorkflow() (*store.MerchantsWorkflow, error) {
	return store.NewMerchantsWithOptions(c.Store.MerchantsOptions())
}

// AccountsWorkflow builds the shop business-account list workflow from the file.
func (c File) AccountsWorkflow() (*store.AccountsWorkflow, error) {
	return store.NewAccountsWithOptions(c.Store.AccountsOptions())
}

// StoreLoginWorkflow builds the shop QR login workflow from the file.
func (c File) StoreLoginWorkflow() (*store.LoginWorkflow, error) {
	return store.NewLoginWithOptions(c.Store.AccountsOptions())
}

// SelectAccountWorkflow builds the persistent-profile business account switch workflow.
func (c File) SelectAccountWorkflow() (*store.SelectAccountWorkflow, error) {
	return store.NewSelectAccountWithOptions(c.Store.AccountsOptions())
}
