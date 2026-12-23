package wxchannels

import (
	"net/http"
	"testing"

	"github.com/ltaoo/echo"
)

// TestChannelsPluginStripsConditionalHeadersOnWebPages verifies that conditional
// cache validation headers are removed for /web/pages/* requests so upstream
// returns 200 text/html instead of 304 Not Modified.
func TestChannelsPluginStripsConditionalHeadersOnWebPages(t *testing.T) {
	plugins := NewInterceptorPlugins(InterceptorConfig{
		Version: "261123",
		Mode:    "release",
	}, nil)
	if len(plugins) < 2 {
		t.Fatalf("expected at least 2 plugins, got %d", len(plugins))
	}
	var channelsPlugin, resPlugin *echo.Plugin
	for _, p := range plugins {
		switch p.Match {
		case "channels.weixin.qq.com":
			channelsPlugin = p
		case "res.wx.qq.com":
			resPlugin = p
		}
	}
	if channelsPlugin == nil || resPlugin == nil {
		t.Fatalf("missing expected plugins: channels=%v res=%v", channelsPlugin != nil, resPlugin != nil)
	}

	req, err := http.NewRequest(http.MethodGet, "https://channels.weixin.qq.com/web/pages/feed?oid=1", nil)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}
	req.Header.Set("If-None-Match", `"etag-1"`)
	req.Header.Set("If-Modified-Since", "Wed, 25 Nov 2026 00:00:00 GMT")

	ctx := &echo.Context{Req: req}
	channelsPlugin.OnRequest(ctx)

	if got := req.Header.Get("If-None-Match"); got != "" {
		t.Errorf("expected If-None-Match to be stripped, got %q", got)
	}
	if got := req.Header.Get("If-Modified-Since"); got != "" {
		t.Errorf("expected If-Modified-Since to be stripped, got %q", got)
	}

	jsReq, err := http.NewRequest(http.MethodGet, "https://res.wx.qq.com/t/wx_fed/finder/web/web-finder/res/js/virtual_svg-icons-register.publish.js", nil)
	if err != nil {
		t.Fatalf("failed to create JS request: %v", err)
	}
	jsReq.Header.Set("If-None-Match", `"etag-js"`)
	jsReq.Header.Set("If-Modified-Since", "Wed, 25 Nov 2026 00:00:00 GMT")
	resPlugin.OnRequest(&echo.Context{Req: jsReq})

	if got := jsReq.Header.Get("If-None-Match"); got != "" {
		t.Errorf("expected JS If-None-Match to be stripped, got %q", got)
	}
	if got := jsReq.Header.Get("If-Modified-Since"); got != "" {
		t.Errorf("expected JS If-Modified-Since to be stripped, got %q", got)
	}
}
