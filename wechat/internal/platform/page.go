// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/internal/platform/page
// +----------------------------------------------------------------------
// Package platform contains shared Web page helpers for WeChat workflows.
package platform

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/darkerjoe/lionrpa/channel"
)

const (
	actionNavigate       = "navigate"
	actionEval           = "eval"
	actionFill           = "fill"
	actionType           = "type"
	actionUpload         = "upload"
	actionPersistCookies = "persist-cookies"
	queryURL             = "url"
	queryScreenshot      = "screenshot"
)

var errNoScreenshot = errors.New("platform: screenshot query returned no evidence")

// Page adapts the RPA Web channel action vocabulary for a workflow page.
// It depends only on the public channel SPI, not browser types.
type Page struct {
	session channel.Session
}

// NewPage wraps an open RPA session.
func NewPage(session channel.Session) *Page {
	return &Page{session: session}
}

// Navigate opens a URL in the current page.
func (p *Page) Navigate(ctx context.Context, target string) error {
	return executeAction(ctx, p.session, actionNavigate, map[string]any{"url": target})
}

// URL returns the current URL; errors are represented as an empty string.
func (p *Page) URL(ctx context.Context) string {
	obs, err := p.session.Observe(ctx, channel.Query{Name: queryURL})
	if err != nil {
		return ""
	}
	var value string
	if err := json.Unmarshal(obs.Data, &value); err != nil {
		return ""
	}
	return value
}

// Eval evaluates a page-level JavaScript expression.
func (p *Page) Eval(ctx context.Context, expression string, args ...any) (any, error) {
	return evalAction(ctx, p.session, "", expression, args...)
}

// Screenshot returns a PNG screenshot.
func (p *Page) Screenshot(ctx context.Context) ([]byte, error) {
	obs, err := p.session.Observe(ctx, channel.Query{Name: queryScreenshot})
	if err != nil {
		return nil, err
	}
	for _, evidence := range obs.Evidence {
		if evidence.Kind != "screenshot" {
			continue
		}
		const prefix = "data:image/png;base64,"
		if !strings.HasPrefix(evidence.URI, prefix) {
			return nil, fmt.Errorf("platform: unexpected screenshot URI")
		}
		data, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(evidence.URI, prefix))
		if err != nil {
			return nil, fmt.Errorf("platform: decode screenshot: %w", err)
		}
		return data, nil
	}
	return nil, errNoScreenshot
}

// PersistCookies extends the expiry of cookies for the current page (or urls)
// without exposing their values to the workflow.
func (p *Page) PersistCookies(ctx context.Context, urls []string, ttl time.Duration) error {
	params := map[string]any{"ttl": ttl.String()}
	if len(urls) > 0 {
		params["urls"] = urls
	}
	return executeAction(ctx, p.session, actionPersistCookies, params)
}

// Shadow returns a region bound to the given Shadow Root host.
func (p *Page) Shadow(selector string) *Region {
	return &Region{session: p.session, shadow: selector}
}

// Region performs actions inside a Shadow Root.
type Region struct {
	session channel.Session
	shadow  string
}

// Eval evaluates JavaScript inside the Shadow Root.
func (r *Region) Eval(ctx context.Context, expression string, args ...any) (any, error) {
	return evalAction(ctx, r.session, r.shadow, expression, args...)
}

// Fill sets an input value inside the Shadow Root.
func (r *Region) Fill(ctx context.Context, selector, value string) error {
	return executeAction(ctx, r.session, actionFill, map[string]any{
		"selector": selector, "value": value, "shadow": r.shadow,
	})
}

// Type types text into an element inside the Shadow Root.
func (r *Region) Type(ctx context.Context, selector, text string) error {
	return executeAction(ctx, r.session, actionType, map[string]any{
		"selector": selector, "text": text, "shadow": r.shadow,
	})
}

// Upload selects files inside the Shadow Root.
func (r *Region) Upload(ctx context.Context, selector string, files []string) error {
	return executeAction(ctx, r.session, actionUpload, map[string]any{
		"selector": selector, "files": files, "shadow": r.shadow,
	})
}

func evalAction(ctx context.Context, session channel.Session, shadow, expression string, args ...any) (any, error) {
	params := map[string]any{"expression": expression}
	if len(args) > 0 {
		params["args"] = args
	}
	if shadow != "" {
		params["shadow"] = shadow
	}
	obs, err := executeActionObservation(ctx, session, actionEval, params)
	if err != nil {
		return nil, err
	}
	var value any
	if err := json.Unmarshal(obs.Data, &value); err != nil {
		return nil, fmt.Errorf("platform: decode eval result: %w", err)
	}
	return value, nil
}

func executeAction(ctx context.Context, session channel.Session, name string, params map[string]any) error {
	_, err := executeActionObservation(ctx, session, name, params)
	return err
}

func executeActionObservation(ctx context.Context, session channel.Session, name string, params map[string]any) (channel.Observation, error) {
	raw, err := json.Marshal(params)
	if err != nil {
		return channel.Observation{}, fmt.Errorf("platform: encode %s params: %w", name, err)
	}
	return session.Execute(ctx, channel.Action{Name: name, Params: raw})
}
