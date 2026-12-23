package wxmp

import (
	"testing"

	"github.com/ltaoo/echo"
)

// TestNewInterceptorPluginsMatchesOnlyMpWeixin verifies that the official-account
// interceptor plugin scopes MITM matching strictly to mp.weixin.qq.com rather than
// all *.qq.com subdomains (such as liteapp.weixin.qq.com or finder.video.qq.com).
func TestNewInterceptorPluginsMatchesOnlyMpWeixin(t *testing.T) {
	plugins := NewInterceptorPlugins(InterceptorConfig{
		Version: "261123",
		Mode:    "release",
	}, nil)
	if len(plugins) != 1 {
		t.Fatalf("expected 1 plugin, got %d", len(plugins))
	}
	pattern := plugins[0].Match
	if pattern != "mp.weixin.qq.com" {
		t.Fatalf("expected Match to be mp.weixin.qq.com, got %q", pattern)
	}
	if !echo.IsMatch("mp.weixin.qq.com", pattern) {
		t.Fatalf("expected mp.weixin.qq.com to match %q", pattern)
	}
	unrelatedHosts := []string{
		"liteapp.weixin.qq.com",
		"finder.video.qq.com",
		"channels.weixin.qq.com",
		"weixin.qq.com",
		"wxs.qq.com",
	}
	for _, host := range unrelatedHosts {
		if echo.IsMatch(host, pattern) {
			t.Errorf("expected unrelated host %q not to match %q", host, pattern)
		}
	}
}
