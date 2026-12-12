package scanner

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/foxshack/goaxe/internal/assets"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

type Scanner struct {
	browser     *rod.Browser
	timeout     time.Duration
	blockAssets bool
}

// New launches and connects to Chromium for scans using the given per-page
// timeout. If blockAssets is true, scans block images, fonts, and media.
func New(ctx context.Context, timeout time.Duration, blockAssets bool) (*Scanner, error) {
	u, err := LaunchChromium(ctx)
	if err != nil {
		return nil, err
	}

	browser := rod.New().Context(ctx).ControlURL(u)
	if err := browser.Connect(); err != nil {
		return nil, err
	}

	return &Scanner{
		browser:     browser,
		timeout:     timeout,
		blockAssets: blockAssets,
	}, nil
}

// Close closes the scanner's browser.
func (s *Scanner) Close() error {
	return s.browser.Close()
}

// Scan audits rawURL in an isolated browser context and returns its report.
// Scan failures are recorded in the report rather than returned as errors.
func (s *Scanner) Scan(ctx context.Context, rawURL string) ScanReport {
	start := time.Now()
	report := ScanReport{URL: rawURL, Success: false}

	incognito, err := s.browser.Incognito()
	if err != nil {
		report.Error = fmt.Sprintf("create incognito context: %v", err)
		report.SetDuration(start)
		return report
	}
	defer incognito.Close()

	pageCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	page, err := incognito.Context(pageCtx).Page(proto.TargetCreateTarget{})
	if err != nil {
		report.Error = fmt.Sprintf("create page: %v", err)
		report.SetDuration(start)
		return report
	}
	defer page.Close()

	if s.blockAssets {
		router := page.HijackRequests()
		router.MustAdd("*", func(ctx *rod.Hijack) {
			switch ctx.Request.Type() {
			case proto.NetworkResourceTypeImage,
				proto.NetworkResourceTypeFont,
				proto.NetworkResourceTypeMedia:
				ctx.Response.Fail(proto.NetworkErrorReasonBlockedByClient)
			default:
				ctx.ContinueRequest(&proto.FetchContinueRequest{})
			}
		})
		go router.Run()
		defer router.Stop()
	}

	var (
		statusMu sync.Mutex
		status   int
	)
	eventWait := page.EachEvent(func(event *proto.NetworkResponseReceived) bool {
		if event.Type == proto.NetworkResourceTypeDocument && event.Response != nil {
			statusMu.Lock()
			status = event.Response.Status
			statusMu.Unlock()
		}
		return false
	})
	go eventWait()

	if err := page.Navigate(rawURL); err != nil {
		report.Error = fmt.Sprintf("navigate: %v", err)
		report.SetDuration(start)
		return report
	}
	if err := page.WaitLoad(); err != nil {
		report.Error = fmt.Sprintf("wait for load: %v", err)
		report.SetDuration(start)
		return report
	}
	if err := page.WaitStable(500 * time.Millisecond); err != nil {
		report.Error = fmt.Sprintf("wait for stable page: %v", err)
		report.SetDuration(start)
		return report
	}

	statusMu.Lock()
	report.StatusCode = status
	statusMu.Unlock()

	if _, err := page.Eval(`source => { eval(source) }`, assets.AxeMinJS); err != nil {
		report.Error = fmt.Sprintf("inject axe-core: %v", err)
		report.SetDuration(start)
		return report
	}

	result, err := page.Eval(`async () => {
		const result = await axe.run(document, {
			resultTypes: ['violations', 'incomplete']
		});
		return JSON.stringify(result);
	}`)
	if err != nil {
		report.Error = fmt.Sprintf("run axe-core: %v", err)
		report.SetDuration(start)
		return report
	}

	var axeResult AxeResult
	if err := json.Unmarshal([]byte(result.Value.Str()), &axeResult); err != nil {
		report.Error = fmt.Sprintf("decode axe-core result: %v", err)
		report.SetDuration(start)
		return report
	}

	if title, err := page.Eval(`() => document.title`); err == nil {
		report.Title = title.Value.Str()
	}
	report.Violations = axeResult.Violations
	report.Incomplete = axeResult.Incomplete
	report.Success = true
	report.SetDuration(start)
	return report
}
