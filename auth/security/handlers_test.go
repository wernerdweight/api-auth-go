package security

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/wernerdweight/api-auth-go/v3/auth/cache"
	"github.com/wernerdweight/api-auth-go/v3/auth/config"
	"github.com/wernerdweight/api-auth-go/v3/auth/constants"
	"github.com/wernerdweight/api-auth-go/v3/auth/contract"
)

func requestTo(url string) *gin.Context {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, url, nil)
	return c
}

func TestShouldAuthenticate(t *testing.T) {
	t.Cleanup(func() {
		config.ProviderInstance.Init(contract.Config{ExcludeHandlers: &[]string{}, TargetHandlers: &[]string{}})
	})
	tests := []struct {
		name    string
		exclude []string
		target  []string
		url     string
		want    bool
	}{
		{"nothing configured", nil, nil, "/a", true},
		{"excluded", []string{"^/a$"}, nil, "/a", false},
		{"exclusion wins over target", []string{"^/a$"}, []string{".*"}, "/a", false},
		{"excluded without the query string only", []string{"^/a$"}, []string{".*"}, "/a?x=1", true},
		{"targeted", nil, []string{"^/a$"}, "/a", true},
		{"not targeted", nil, []string{"^/b$"}, "/a", false},
		{"invalid exclude pattern does not disable authentication", []string{"(["}, []string{".*"}, "/a", true},
		{"valid pattern after an invalid one still applies", []string{"([", "^/a$"}, []string{".*"}, "/a", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config.ProviderInstance.Init(contract.Config{ExcludeHandlers: &tt.exclude, TargetHandlers: &tt.target})
			if got := shouldAuthenticate(requestTo(tt.url)); got != tt.want {
				t.Errorf("shouldAuthenticate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAuthenticateApiClientByOneOffToken_TargetHandlers(t *testing.T) {
	driver := cache.NewMemoryCacheDriver()
	driver.Init("test:", time.Hour)
	config.ProviderInstance.Init(contract.Config{Cache: &contract.CacheConfig{Driver: driver}})
	t.Cleanup(func() {
		config.ProviderInstance.Init(contract.Config{TargetOneOffTokenHandlers: &[]string{}})
	})
	tests := []struct {
		name    string
		targets []string
		allowed bool
	}{
		{"none", nil, true},
		{"in scope", []string{"^/a$"}, true},
		{"out of scope", []string{"^/b$"}, false},
		{"only an invalid pattern", []string{"(["}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config.ProviderInstance.Init(contract.Config{TargetOneOffTokenHandlers: &tt.targets})
			c := requestTo("/a")
			c.Request.Header.Set(constants.OneOffTokenHeader, "unknown")
			_, err := authenticateApiClientByOneOffToken(c)
			if notAllowed := nil != err && contract.OneOffTokenNotAllowed == err.Code; notAllowed == tt.allowed {
				t.Errorf("error = %v, want allowed = %v", err, tt.allowed)
			}
		})
	}
}
