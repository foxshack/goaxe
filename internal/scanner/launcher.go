package scanner

import (
	"context"

	"github.com/go-rod/rod/lib/launcher"
)

// LaunchChromium starts headless Chromium without its sandbox and returns its
// browser control URL.
func LaunchChromium(ctx context.Context) (string, error) {
	l := launcher.New().Context(ctx).Headless(true).NoSandbox(true)
	return l.Launch()
}
