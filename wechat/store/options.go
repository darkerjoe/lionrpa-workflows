// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/store/options
// +----------------------------------------------------------------------
// Package store contains read-only WeChat Store data workflows.
package store

import "time"

const (
	// DefaultChannelName is the RPA Web channel used by store workflows.
	DefaultChannelName = "web"
	// DefaultShadowHost is the micro-app host used by WeChat Store pages.
	DefaultShadowHost = "micro-app"
	// DefaultUITimeout bounds page readiness checks.
	DefaultUITimeout = 30 * time.Second
	// DefaultLoginWait bounds how long a login may take after a human request.
	DefaultLoginWait = 2 * time.Minute
	// DefaultPollInterval is the poll interval for page readiness.
	DefaultPollInterval = 500 * time.Millisecond

	// DefaultLeadersLoginURL is the alliance-agency login entry.
	DefaultLeadersLoginURL = "https://store.weixin.qq.com/ec-agency/"
	// DefaultLeadersDataURL is the alliance-agency data center.
	DefaultLeadersDataURL = "https://store.weixin.qq.com/ec-agency/data/home"
	// DefaultPeriodTabLabel is the provided 30-day data range.
	DefaultPeriodTabLabel = "近30天"
	// DefaultLeaderProductsURL is the target-goods page.
	DefaultLeaderProductsURL = "https://store.weixin.qq.com/ec-agency/goods/pool/target-goods"
	// DefaultSupplyTabLabel is the only tab the product workflow may read.
	DefaultSupplyTabLabel = "商家供货"
	// DefaultMerchantsLoginURL is the shop login entry.
	DefaultMerchantsLoginURL = "https://store.weixin.qq.com/shop?fromScene=6"
	// DefaultMerchantsHomeURL is the shop home page.
	DefaultMerchantsHomeURL = "https://store.weixin.qq.com/shop/home"
	// DefaultMerchantsProfileURL is the shop profile page.
	DefaultMerchantsProfileURL = "https://store.weixin.qq.com/shop/setting/profile"
	// DefaultMerchantsBasicInfoURL is the shop basic-info page with the shop ID.
	DefaultMerchantsBasicInfoURL = "https://store.weixin.qq.com/shop/setting/home"
	// DefaultMerchantsGoodsURL is the shop goods-list page.
	DefaultMerchantsGoodsURL = "https://store.weixin.qq.com/shop/goods/list"
	// DefaultAgencyLoginCookie is set by the alliance-agency login.
	DefaultAgencyLoginCookie = "mcn_magic"
	// DefaultMerchantLoginCookie is set by the shop login.
	DefaultMerchantLoginCookie = "biz_magic"

	// DefaultMaxItems is the default item cap for list crawls.
	DefaultMaxItems = 100
	// MaxAllowedItems is the hard upper bound for list crawls.
	MaxAllowedItems = 500
)

// CommonOptions configures the RPA Web channel and login handshake shared by
// the store data workflows.
type CommonOptions struct {
	ChannelName  string
	ShadowHost   string
	UITimeout    time.Duration
	LoginWait    time.Duration
	PollInterval time.Duration
}

// DefaultCommonOptions returns the common store workflow defaults.
func DefaultCommonOptions() CommonOptions {
	return CommonOptions{
		ChannelName:  DefaultChannelName,
		ShadowHost:   DefaultShadowHost,
		UITimeout:    DefaultUITimeout,
		LoginWait:    DefaultLoginWait,
		PollInterval: DefaultPollInterval,
	}
}

// Validate rejects empty or non-positive common values.
func (o CommonOptions) Validate() error {
	if o.ChannelName == "" || o.ShadowHost == "" || o.UITimeout <= 0 || o.LoginWait <= 0 || o.PollInterval <= 0 {
		return errInvalidOptions("common store options are incomplete")
	}
	return nil
}

// LeadersOptions configures wechat.leaders.crawl.
type LeadersOptions struct {
	Common         CommonOptions
	LoginURL       string
	DataURL        string
	PeriodTabLabel string
	LoginCookie    string
}

// DefaultLeadersOptions returns defaults for the leader data-center workflow.
func DefaultLeadersOptions() LeadersOptions {
	return LeadersOptions{
		Common:         DefaultCommonOptions(),
		LoginURL:       DefaultLeadersLoginURL,
		DataURL:        DefaultLeadersDataURL,
		PeriodTabLabel: DefaultPeriodTabLabel,
		LoginCookie:    DefaultAgencyLoginCookie,
	}
}

// LeaderProductsOptions configures wechat.leader_products.crawl.
type LeaderProductsOptions struct {
	Common          CommonOptions
	LoginURL        string
	DataURL         string
	SupplyTabLabel  string
	LoginCookie     string
	DefaultMaxItems int
	MaxAllowedItems int
}

// DefaultLeaderProductsOptions returns defaults for the target-goods workflow.
func DefaultLeaderProductsOptions() LeaderProductsOptions {
	return LeaderProductsOptions{
		Common:          DefaultCommonOptions(),
		LoginURL:        DefaultLeadersLoginURL,
		DataURL:         DefaultLeaderProductsURL,
		SupplyTabLabel:  DefaultSupplyTabLabel,
		LoginCookie:     DefaultAgencyLoginCookie,
		DefaultMaxItems: DefaultMaxItems,
		MaxAllowedItems: MaxAllowedItems,
	}
}

// MerchantsOptions configures wechat.merchants.crawl.
type MerchantsOptions struct {
	Common        CommonOptions
	LoginURL      string
	HomeURL       string
	ProfileURL    string
	BasicInfoURL  string
	GoodsURL      string
	LoginCookie   string
	GoodsPageSize int
	MaxGoodsPages int
	GoodsSettle   time.Duration
}

// DefaultMerchantsOptions returns defaults for the merchant workflow.
func DefaultMerchantsOptions() MerchantsOptions {
	return MerchantsOptions{
		Common:        DefaultCommonOptions(),
		LoginURL:      DefaultMerchantsLoginURL,
		HomeURL:       DefaultMerchantsHomeURL,
		ProfileURL:    DefaultMerchantsProfileURL,
		BasicInfoURL:  DefaultMerchantsBasicInfoURL,
		GoodsURL:      DefaultMerchantsGoodsURL,
		LoginCookie:   DefaultMerchantLoginCookie,
		GoodsPageSize: 50,
		MaxGoodsPages: 100,
		GoodsSettle:   5 * time.Second,
	}
}
