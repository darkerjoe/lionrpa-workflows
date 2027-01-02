// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/videos/publish/publish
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
	"strings"
	"time"

	"github.com/darkerjoe/lionrpa-workflows/wechat/internal/platform"
	"github.com/darkerjoe/lionrpa/human"
)

func (w *PublishWorkflow) openCreatePage(ctx context.Context, page *platform.Page) error {
	if err := page.Navigate(ctx, w.homeURL); err != nil {
		return err
	}
	if err := w.waitFor(ctx, w.uiTimeout, func() (bool, error) {
		return w.isLoggedIn(ctx, page), nil
	}); err != nil {
		return err
	}

	shadow := page.Shadow(w.shadowHost)
	clicked, err := clickVisibleButton(ctx, shadow, w.buttonSelector, w.createButtonText)
	if err != nil {
		return err
	}
	if !clicked {
		return errors.New("发表视频 button not found")
	}
	return w.waitFor(ctx, w.uiTimeout, func() (bool, error) {
		if !strings.Contains(page.URL(ctx), w.createPathContains) {
			return false, nil
		}
		raw, err := page.Eval(ctx, fmt.Sprintf(`(() => {
			const host = document.querySelector(%q);
			if (!host || !host.shadowRoot) return false;
			return !!host.shadowRoot.querySelector(%q);
		})()`, w.shadowHost, w.videoInput))
		if err != nil {
			return false, nil
		}
		ready, ok := raw.(bool)
		return ok && ready, nil
	})
}

func (w *PublishWorkflow) uploadVideo(ctx context.Context, page *platform.Page, video string) (*human.Request, error) {
	shadow := page.Shadow(w.shadowHost)
	if err := shadow.Upload(ctx, w.videoInput, []string{video}); err != nil {
		return nil, err
	}
	// The browser's file-input API sets a path on the hidden input, but the
	// current platform's Ant Upload inside a shadow root does not process that
	// change event. If the upload area is still present, inject the same file
	// through a DataTransfer-backed File so the page's own handler runs.
	if !w.videoUploadStarted(ctx, shadow, 2*time.Second) {
		if err := w.injectVideoFile(ctx, shadow, video); err != nil {
			return nil, err
		}
	}
	// Do not wait for the publish button here: the platform may keep it disabled
	// until the title/description are filled. Check for a verification modal,
	// then continue with cover/metadata before waiting for the enabled button.
	verification, err := w.verificationRequest(ctx, page, shadow)
	if err != nil {
		return nil, err
	}
	return verification, nil
}

func (w *PublishWorkflow) videoUploadStarted(ctx context.Context, shadow *platform.Region, wait time.Duration) bool {
	deadline := time.Now().Add(wait)
	for {
		raw, err := shadow.Eval(ctx, `(() => {
			const visible = (el) => {
				const rect = el.getBoundingClientRect();
				return rect.width > 0 && rect.height > 0;
			};
			return ![...this.querySelectorAll('.ant-upload')].some(visible);
		})()`)
		if err == nil {
			if started, ok := raw.(bool); ok && started {
				return true
			}
		}
		if time.Now().After(deadline) {
			return false
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(w.pollInterval):
		}
	}
}

const maxInlineUploadBytes = 64 << 20

func (w *PublishWorkflow) injectVideoFile(ctx context.Context, shadow *platform.Region, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read video for upload: %w", err)
	}
	if len(data) > maxInlineUploadBytes {
		return fmt.Errorf("video is too large for shadow file-input fallback: %d bytes", len(data))
	}
	encoded := base64.StdEncoding.EncodeToString(data)
	name, _ := json.Marshal(filepath.Base(path))
	raw, err := shadow.Eval(ctx, `(() => {
		const input = this.querySelector('input[type=file][accept*="video"]');
		if (!input) return false;
		const binary = atob(`+jsonString(encoded)+`);
		const bytes = new Uint8Array(binary.length);
		for (let i = 0; i < binary.length; i++) bytes[i] = binary.charCodeAt(i);
		const transfer = new DataTransfer();
		transfer.items.add(new File([bytes], `+string(name)+`, {type: 'video/mp4'}));
		input.files = transfer.files;
		input.dispatchEvent(new Event('input', {bubbles: true}));
		input.dispatchEvent(new Event('change', {bubbles: true}));
		return true;
	})()`)
	if err != nil {
		return fmt.Errorf("inject video file: %w", err)
	}
	if started, ok := raw.(bool); !ok || !started {
		return errors.New("video file input was not found for shadow fallback")
	}
	return nil
}

func jsonString(value string) string {
	encoded, _ := json.Marshal(value)
	return string(encoded)
}

func (w *PublishWorkflow) waitForPublishReady(ctx context.Context, page *platform.Page) (*human.Request, error) {
	shadow := page.Shadow(w.shadowHost)
	deadline := time.Now().Add(w.uploadTimeout)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		verification, err := w.verificationRequest(ctx, page, shadow)
		if err != nil {
			return nil, err
		}
		if verification != nil {
			return verification, nil
		}
		ready, err := visibleButtonReady(ctx, shadow, w.buttonSelector, w.publishButtonText)
		if err == nil && ready {
			return nil, nil
		}
		if time.Now().After(deadline) {
			state, _ := shadow.Eval(ctx, `(() => {
				const visible = (el) => {
					const rect = el.getBoundingClientRect();
					return rect.width > 0 && rect.height > 0;
				};
				return JSON.stringify({
					url: location.href,
					text: (this.innerText || '').trim().slice(0, 600),
					buttons: [...this.querySelectorAll('button,[role=button]')]
						.filter(visible)
						.map((el) => ({text: (el.innerText || '').trim().slice(0, 40), disabled: !!el.disabled, cls: String(el.className || '').slice(0, 80)}))
						.slice(0, 20)
				});
			})()`)
			return nil, fmt.Errorf("timed out after %s: %v", w.uploadTimeout, state)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(w.pollInterval):
		}
	}
}

type verificationRequestData struct {
	URL         string `json:"url"`
	ImageBase64 string `json:"image_base64,omitempty"`
	MediaType   string `json:"media_type,omitempty"`
}

const verificationPrompt = "请在手机微信中由管理员扫码完成实名验证，验证后重新执行发布任务。"

func (w *PublishWorkflow) verificationRequest(
	ctx context.Context,
	page *platform.Page,
	shadow *platform.Region,
) (*human.Request, error) {
	deadline := time.Now().Add(w.uiTimeout)
	for {
		raw, err := shadow.Eval(ctx, `(() => {
			const visible = (el) => {
				const rect = el.getBoundingClientRect();
				return rect.width > 0 && rect.height > 0;
			};
			const dialog = [...this.querySelectorAll('.common-dialog.mobile-guide-qr-code')]
				.find((el) => visible(el));
			if (!dialog) return '';
			const image = [...dialog.querySelectorAll('img')].find(
				(el) => (el.src || '').startsWith('data:image/png;base64,')
			);
			return image ? image.src : ' ';
		})()`)
		if err != nil {
			return nil, err
		}
		source, ok := raw.(string)
		if !ok || source == "" {
			return nil, nil
		}
		data := verificationRequestData{URL: page.URL(ctx)}
		if marker := strings.Index(source, ","); marker >= 0 && strings.HasPrefix(source, "data:image/") {
			base64Data := source[marker+1:]
			if _, decodeErr := base64.StdEncoding.DecodeString(base64Data); decodeErr != nil {
				return nil, fmt.Errorf("decode verification QR: %w", decodeErr)
			}
			data.ImageBase64 = base64Data
			data.MediaType = "image/png"
		} else if time.Now().Before(deadline) {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(w.pollInterval):
				continue
			}
		}
		if data.ImageBase64 == "" {
			if screenshot, shotErr := page.Screenshot(ctx); shotErr == nil && len(screenshot) > 0 {
				data.ImageBase64 = base64.StdEncoding.EncodeToString(screenshot)
				data.MediaType = "image/png"
			}
		}
		encoded, err := json.Marshal(data)
		if err != nil {
			return nil, err
		}
		return &human.Request{
			Kind:   human.KindQRCode,
			Prompt: verificationPrompt,
			Data:   encoded,
		}, nil
	}
}

func (w *PublishWorkflow) uploadCover(ctx context.Context, page *platform.Page, cover string) error {
	shadow := page.Shadow(w.shadowHost)
	clicked, err := clickVisibleText(ctx, shadow, w.textSelector, w.coverEditButtonText)
	if err != nil {
		return err
	}
	if !clicked {
		return errors.New("cover edit control not found")
	}
	if err := w.waitFor(ctx, w.uiTimeout, func() (bool, error) {
		visible, err := visibleButton(ctx, shadow, w.buttonSelector, w.confirmButtonText)
		if err != nil {
			return false, nil
		}
		return visible, nil
	}); err != nil {
		return err
	}
	if err := shadow.Upload(ctx, w.coverInput, []string{cover}); err != nil {
		return err
	}
	if err := sleepCtx(ctx, w.coverWait); err != nil {
		return err
	}
	clicked, err = clickVisibleButton(ctx, shadow, w.buttonSelector, w.confirmButtonText)
	if err != nil {
		return err
	}
	if !clicked {
		return errors.New("cover confirm button not found")
	}
	return w.waitFor(ctx, w.uiTimeout, func() (bool, error) {
		visible, err := visibleButton(ctx, shadow, w.buttonSelector, w.confirmButtonText)
		if err != nil {
			return false, nil
		}
		return !visible, nil
	})
}

func (w *PublishWorkflow) fillMetadata(
	ctx context.Context,
	page *platform.Page,
	title string,
	description string,
) error {
	shadow := page.Shadow(w.shadowHost)
	if err := shadow.Fill(ctx, w.titleInput, title); err != nil {
		return err
	}
	if err := shadow.Type(ctx, w.descriptionArea, description); err != nil {
		return err
	}

	titleRaw, err := shadow.Eval(ctx, fmt.Sprintf(
		`(() => { const el = this.querySelector(%q); return el ? el.value : ''; })()`,
		w.titleInput,
	))
	if err != nil {
		return err
	}
	titleNow, _ := titleRaw.(string)
	if titleNow != title {
		return errors.New("short title was not applied")
	}
	descriptionRaw, err := shadow.Eval(ctx, fmt.Sprintf(
		`(() => { const el = this.querySelector(%q); return el ? el.innerText : ''; })()`,
		w.descriptionArea,
	))
	if err != nil {
		return err
	}
	descriptionNow, _ := descriptionRaw.(string)
	if strings.TrimSpace(descriptionNow) != strings.TrimSpace(description) {
		return errors.New("description was not applied")
	}
	return nil
}

func (w *PublishWorkflow) publish(ctx context.Context, page *platform.Page) error {
	shadow := page.Shadow(w.shadowHost)
	clicked, err := clickVisibleButton(ctx, shadow, w.buttonSelector, w.publishButtonText)
	if err != nil {
		return err
	}
	if !clicked {
		return errors.New("发表 button not found")
	}
	return w.waitFor(ctx, w.publishTimeout, func() (bool, error) {
		return strings.Contains(page.URL(ctx), w.listPathContains), nil
	})
}

func clickVisibleButton(ctx context.Context, shadow *platform.Region, selector, text string) (bool, error) {
	raw, err := shadow.Eval(ctx, fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const candidates = [...this.querySelectorAll(%q)]
			.filter((el) => visible(el) && (el.innerText || '').trim() === %q);
		if (!candidates.length) return false;
		candidates[candidates.length - 1].click();
		return true;
	})()`, selector, text))
	if err != nil {
		return false, err
	}
	clicked, ok := raw.(bool)
	return ok && clicked, nil
}

func clickVisibleText(ctx context.Context, shadow *platform.Region, selector, text string) (bool, error) {
	raw, err := shadow.Eval(ctx, fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const candidates = [...this.querySelectorAll(%q)]
			.filter((el) => visible(el) && (el.innerText || '').trim() === %q);
		if (!candidates.length) return false;
		candidates[candidates.length - 1].click();
		return true;
	})()`, selector, text))
	if err != nil {
		return false, err
	}
	clicked, ok := raw.(bool)
	return ok && clicked, nil
}

func visibleButton(ctx context.Context, shadow *platform.Region, selector, text string) (bool, error) {
	raw, err := shadow.Eval(ctx, fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		return [...this.querySelectorAll(%q)]
			.some((el) => visible(el) && (el.innerText || '').trim() === %q);
	})()`, selector, text))
	if err != nil {
		return false, err
	}
	visible, ok := raw.(bool)
	return ok && visible, nil
}

func visibleButtonReady(ctx context.Context, shadow *platform.Region, selector, text string) (bool, error) {
	raw, err := shadow.Eval(ctx, fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const button = [...this.querySelectorAll(%q)]
			.find((el) => visible(el) && (el.innerText || '').trim() === %q);
		if (!button) return false;
		const cls = button.className && button.className.toString ? button.className.toString() : '';
		return !button.disabled && !cls.includes('disabled');
	})()`, selector, text))
	if err != nil {
		return false, err
	}
	ready, ok := raw.(bool)
	return ok && ready, nil
}

func sleepCtx(ctx context.Context, duration time.Duration) error {
	if duration <= 0 {
		return nil
	}
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
