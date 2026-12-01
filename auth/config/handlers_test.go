package config

import (
	"bytes"
	"log"
	"strings"
	"testing"

	"github.com/wernerdweight/api-auth-go/v3/auth/contract"
)

func TestHandlerPatterns(t *testing.T) {
	tests := []struct {
		name     string
		patterns *[]string
		url      string
		excluded bool
		target   bool
	}{
		{"nil", nil, "/a", false, true},
		{"empty", &[]string{}, "/a", false, true},
		{"match", &[]string{"^/b$", "^/a$"}, "/a", true, true},
		{"no match", &[]string{"^/b$"}, "/a", false, false},
		{"unanchored", &[]string{"b"}, "/abc", true, true},
		{"query string is part of the URL", &[]string{"^/a$"}, "/a?x=1", false, false},
		{"invalid pattern is skipped", &[]string{"([", "^/a$"}, "/a", true, true},
		{"only invalid patterns match nothing", &[]string{"(["}, "/a", false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newTestProvider()
			p.Init(contract.Config{
				ExcludeHandlers:           tt.patterns,
				TargetHandlers:            tt.patterns,
				TargetOneOffTokenHandlers: tt.patterns,
			})
			if got := p.IsExcludedHandler(tt.url); got != tt.excluded {
				t.Errorf("IsExcludedHandler() = %v, want %v", got, tt.excluded)
			}
			if got := p.IsTargetHandler(tt.url); got != tt.target {
				t.Errorf("IsTargetHandler() = %v, want %v", got, tt.target)
			}
			if got := p.IsTargetOneOffTokenHandler(tt.url); got != tt.target {
				t.Errorf("IsTargetOneOffTokenHandler() = %v, want %v", got, tt.target)
			}
		})
	}
}

func TestHandlerPatterns_Reinit(t *testing.T) {
	p := newTestProvider()
	p.Init(contract.Config{ExcludeHandlers: &[]string{"^/a$"}})
	p.Init(contract.Config{})
	if !p.IsExcludedHandler("/a") {
		t.Error("a config without exclude handlers must keep the current ones")
	}
	p.Init(contract.Config{ExcludeHandlers: &[]string{"^/b$"}})
	if p.IsExcludedHandler("/a") || !p.IsExcludedHandler("/b") {
		t.Error("new exclude handlers must replace the current ones")
	}
}

func TestHandlerPatterns_InvalidPatternLoggedOnce(t *testing.T) {
	var out bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&out)
	defer log.SetOutput(previous)

	p := newTestProvider()
	p.Init(contract.Config{ExcludeHandlers: &[]string{"(["}})
	for i := 0; i < 3; i++ {
		p.IsExcludedHandler("/a")
	}
	if got := strings.Count(out.String(), "can't compile exclude handler pattern '(['"); got != 1 {
		t.Errorf("invalid pattern logged %d times, want 1", got)
	}
}

func BenchmarkIsExcludedHandler(b *testing.B) {
	p := newTestProvider()
	p.Init(contract.Config{ExcludeHandlers: &[]string{"^/health/?$", "^/items/[a-zA-Z0-9-]+/?$"}})
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		p.IsExcludedHandler("/users/list")
	}
}

func newTestProvider() *Provider {
	return &Provider{config: contract.Config{Cache: &contract.CacheConfig{}, User: &contract.UserConfig{}}}
}
