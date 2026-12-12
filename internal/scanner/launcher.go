package scanner

import (
	"context"

	"github.com/go-rod/rod/lib/launcher"
)

func LaunchChromium(ctx context.Context) (string, error) {
	l := launcher.New().Context(ctx).Headless(true).NoSandbox(true)
	return l.Launch()
}
