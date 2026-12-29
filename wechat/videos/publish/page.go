// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/videos/publish/page
// +----------------------------------------------------------------------
package publish

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/darkerjoe/lionrpa/channel"
)

const (
	actionNavigate  = "navigate"
	actionEval      = "eval"
	actionFill      = "fill"
	actionType      = "type"
	actionUpload    = "upload"
	queryURL        = "url"
	queryScreenshot = "screenshot"
)

var errNoScreenshot = errors.New("wechat.videos.publish: screenshot query returned no evidence")

// page adapts the RPA Web channel action vocabulary for the publish workflow.
// It intentionally depends only on the public channel SPI, not browser types.
type page struct {
	session channel.Session
}

func newPage(session channel.Session) *page {
	return &page{session: session}
}

func (p *page) navigate(ctx context.Context, target string) error {
	return executeAction(ctx, p.session, actionNavigate, map[string]any{"url": target})
}

func (p *page) url(ctx context.Context) string {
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

func (p *page) eval(ctx context.Context, expression string, args ...any) (any, error) {
	return evalAction(ctx, p.session, "", expression, args...)
}

func (p *page) screenshot(ctx context.Context) ([]byte, error) {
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
			return nil, fmt.Errorf("wechat.videos.publish: unexpected screenshot URI")
		}
		data, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(evidence.URI, prefix))
		if err != nil {
			return nil, fmt.Errorf("wechat.videos.publish: decode screenshot: %w", err)
		}
		return data, nil
	}
	return nil, errNoScreenshot
}

func (p *page) shadow(selector string) *region {
	return &region{session: p.session, shadow: selector}
}

// region performs actions inside a Shadow Root.
type region struct {
	session channel.Session
	shadow  string
}

func (r *region) eval(ctx context.Context, expression string, args ...any) (any, error) {
	return evalAction(ctx, r.session, r.shadow, expression, args...)
}

func (r *region) fill(ctx context.Context, selector, value string) error {
	return executeAction(ctx, r.session, actionFill, map[string]any{
		"selector": selector, "value": value, "shadow": r.shadow,
	})
}

func (r *region) typeText(ctx context.Context, selector, text string) error {
	return executeAction(ctx, r.session, actionType, map[string]any{
		"selector": selector, "text": text, "shadow": r.shadow,
	})
}

func (r *region) upload(ctx context.Context, selector string, files []string) error {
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
		return nil, fmt.Errorf("wechat.videos.publish: decode eval result: %w", err)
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
		return channel.Observation{}, fmt.Errorf("wechat.videos.publish: encode %s params: %w", name, err)
	}
	return session.Execute(ctx, channel.Action{Name: name, Params: raw})
}
