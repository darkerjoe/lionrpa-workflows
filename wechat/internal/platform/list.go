// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/internal/platform/list
// +----------------------------------------------------------------------
package platform

import (
	"context"
	"encoding/json"
	"fmt"
)

// Default list selectors are based on the current mock content-list page.
// They must be verified against the real 视频号助手 page before production use.
const (
	DefaultItemSelector         = "[data-video-item]"
	DefaultTitleSelector        = "[data-video-title]"
	DefaultPlatformIDAttribute  = "data-video-id"
	DefaultStatusAttribute      = "data-status"
	DefaultPublishedAtAttribute = "data-published-at"
	DefaultLinkSelector         = "a"
	DefaultImageSelector        = "img"
	DefaultMetricSelector       = "[data-metric]"
	DefaultMetricNameAttribute  = "data-metric"
	DefaultMetricValueAttribute = "data-value"
)

// Video is one normalized item read from a content list.
type Video struct {
	PlatformID  string            `json:"platform_id,omitempty"`
	Title       string            `json:"title"`
	Status      string            `json:"status,omitempty"`
	PublishedAt string            `json:"published_at,omitempty"`
	URL         string            `json:"url,omitempty"`
	CoverURL    string            `json:"cover_url,omitempty"`
	Metrics     map[string]string `json:"metrics,omitempty"`
}

// ListOptions selects the Shadow Root, item markers, attributes and selectors.
type ListOptions struct {
	ShadowHost           string
	ItemSelector         string
	TitleSelector        string
	PlatformIDAttribute  string
	StatusAttribute      string
	PublishedAtAttribute string
	LinkSelector         string
	ImageSelector        string
	MetricSelector       string
	MetricNameAttribute  string
	MetricValueAttribute string
}

// ListVideos reads the current visible video list from the page.
func ListVideos(ctx context.Context, page *Page, opts ListOptions) ([]Video, error) {
	if opts.ShadowHost == "" {
		opts.ShadowHost = defaultShadowHost
	}
	if opts.ItemSelector == "" {
		opts.ItemSelector = DefaultItemSelector
	}
	if opts.TitleSelector == "" {
		opts.TitleSelector = DefaultTitleSelector
	}
	if opts.PlatformIDAttribute == "" {
		opts.PlatformIDAttribute = DefaultPlatformIDAttribute
	}
	if opts.StatusAttribute == "" {
		opts.StatusAttribute = DefaultStatusAttribute
	}
	if opts.PublishedAtAttribute == "" {
		opts.PublishedAtAttribute = DefaultPublishedAtAttribute
	}
	if opts.LinkSelector == "" {
		opts.LinkSelector = DefaultLinkSelector
	}
	if opts.ImageSelector == "" {
		opts.ImageSelector = DefaultImageSelector
	}
	if opts.MetricSelector == "" {
		opts.MetricSelector = DefaultMetricSelector
	}
	if opts.MetricNameAttribute == "" {
		opts.MetricNameAttribute = DefaultMetricNameAttribute
	}
	if opts.MetricValueAttribute == "" {
		opts.MetricValueAttribute = DefaultMetricValueAttribute
	}
	script := fmt.Sprintf(`(() => {
		const host = document.querySelector(%q);
		const root = host && host.shadowRoot ? host.shadowRoot : document;
		return [...root.querySelectorAll(%q)].map((el) => {
			const titleEl = el.querySelector(%q);
			const linkEl = el.querySelector(%q);
			const imageEl = el.querySelector(%q);
			const metrics = {};
			for (const m of el.querySelectorAll(%q)) {
				const name = m.getAttribute(%q);
				if (name) metrics[name] = m.getAttribute(%q) || (m.textContent || '').trim();
			}
			return {
				platform_id: el.getAttribute(%q) || '',
				title: titleEl ? (titleEl.innerText || titleEl.textContent || '').trim() : '',
				status: el.getAttribute(%q) || '',
				published_at: el.getAttribute(%q) || '',
				url: linkEl ? linkEl.href : '',
				cover_url: imageEl ? imageEl.src : '',
				metrics: metrics
			};
		});
	})()`, opts.ShadowHost, opts.ItemSelector, opts.TitleSelector, opts.LinkSelector, opts.ImageSelector,
		opts.MetricSelector, opts.MetricNameAttribute, opts.MetricValueAttribute,
		opts.PlatformIDAttribute, opts.StatusAttribute, opts.PublishedAtAttribute)
	raw, err := page.Eval(ctx, script)
	if err != nil {
		return nil, fmt.Errorf("platform: read content list: %w", err)
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("platform: encode content list: %w", err)
	}
	var items []Video
	if err := json.Unmarshal(encoded, &items); err != nil {
		return nil, fmt.Errorf("platform: decode content list: %w", err)
	}
	return items, nil
}
