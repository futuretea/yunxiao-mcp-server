package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func newValidConfig() *StaticConfig {
	return &StaticConfig{
		Port:                  0,
		LogLevel:              "info",
		BaseURL:               DefaultBaseURL,
		ReadOnly:              true,
		RequestTimeoutSeconds: 30,
	}
}

func TestValidateValidConfig(t *testing.T) {
	if err := newValidConfig().Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
}

func TestValidateRejectsInvalidPort(t *testing.T) {
	cfg := newValidConfig()
	cfg.Port = 70000

	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() expected invalid port error")
	}
}

func TestValidateRejectsInvalidBaseURL(t *testing.T) {
	cfg := newValidConfig()
	cfg.BaseURL = "openapi-rdc.aliyuncs.com"

	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() expected invalid base_url error")
	}
}

func TestGetPortString(t *testing.T) {
	tests := []struct {
		name string
		port int
		want string
	}{
		{name: "stdio", port: 0, want: ""},
		{name: "http", port: 8080, want: ":8080"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &StaticConfig{Port: tt.port}
			if got := cfg.GetPortString(); got != tt.want {
				t.Fatalf("GetPortString() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLoadConfigReadsPrefixedEnvironment(t *testing.T) {
	t.Setenv("YUNXIAO_MCP_ACCESS_TOKEN", "prefixed-token")
	t.Setenv("YUNXIAO_MCP_BASE_URL", "https://example.com/yunxiao")

	cfg, err := LoadConfig("", viper.New())
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.AccessToken != "prefixed-token" {
		t.Fatalf("AccessToken = %q, want prefixed-token", cfg.AccessToken)
	}
	if cfg.BaseURL != "https://example.com/yunxiao" {
		t.Fatalf("BaseURL = %q", cfg.BaseURL)
	}
}

func TestLoadConfigReadsInsecureSkipTLSVerifyEnvironment(t *testing.T) {
	t.Setenv("YUNXIAO_MCP_INSECURE_SKIP_TLS_VERIFY", "true")

	cfg, err := LoadConfig("", viper.New())
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if !cfg.InsecureSkipTLSVerify {
		t.Fatal("InsecureSkipTLSVerify = false, want true")
	}
}

func TestLoadConfigReadsLegacyEnvironment(t *testing.T) {
	t.Setenv("YUNXIAO_MCP_ACCESS_TOKEN", "")
	t.Setenv("YUNXIAO_MCP_BASE_URL", "")
	t.Setenv("YUNXIAO_ACCESS_TOKEN", "legacy-token")
	t.Setenv("YUNXIAO_API_BASE_URL", "https://legacy.example.com")

	cfg, err := LoadConfig("", viper.New())
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.AccessToken != "legacy-token" {
		t.Fatalf("AccessToken = %q, want legacy-token", cfg.AccessToken)
	}
	if cfg.BaseURL != "https://legacy.example.com" {
		t.Fatalf("BaseURL = %q", cfg.BaseURL)
	}
}

func TestLoadConfigPrefixedEnvironmentOverridesLegacyEnvironment(t *testing.T) {
	t.Setenv("YUNXIAO_MCP_ACCESS_TOKEN", "prefixed-token")
	t.Setenv("YUNXIAO_ACCESS_TOKEN", "legacy-token")
	t.Setenv("YUNXIAO_MCP_BASE_URL", "https://prefixed.example.com")
	t.Setenv("YUNXIAO_API_BASE_URL", "https://legacy.example.com")

	cfg, err := LoadConfig("", viper.New())
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.AccessToken != "prefixed-token" {
		t.Fatalf("AccessToken = %q, want prefixed-token", cfg.AccessToken)
	}
	if cfg.BaseURL != "https://prefixed.example.com" {
		t.Fatalf("BaseURL = %q", cfg.BaseURL)
	}
}

func TestLoadConfigLegacyEnvironmentOverridesConfigFile(t *testing.T) {
	t.Setenv("YUNXIAO_MCP_ACCESS_TOKEN", "")
	t.Setenv("YUNXIAO_MCP_BASE_URL", "")
	t.Setenv("YUNXIAO_ACCESS_TOKEN", "legacy-token")
	t.Setenv("YUNXIAO_API_BASE_URL", "https://legacy.example.com")

	configPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(configPath, []byte(`
access_token: file-token
base_url: https://file.example.com
`), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := LoadConfig(configPath, viper.New())
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.AccessToken != "legacy-token" {
		t.Fatalf("AccessToken = %q, want legacy-token", cfg.AccessToken)
	}
	if cfg.BaseURL != "https://legacy.example.com" {
		t.Fatalf("BaseURL = %q", cfg.BaseURL)
	}
}

func TestLoadConfigExplicitSetOverridesEnvironment(t *testing.T) {
	t.Setenv("YUNXIAO_MCP_ACCESS_TOKEN", "env-token")

	v := viper.New()
	v.Set("access_token", "explicit-token")

	cfg, err := LoadConfig("", v)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.AccessToken != "explicit-token" {
		t.Fatalf("AccessToken = %q, want explicit-token", cfg.AccessToken)
	}
}

func TestValidateRejectsInvalidLogLevel(t *testing.T) {
	cfg := newValidConfig()
	cfg.LogLevel = "not_a_level"

	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() expected invalid log_level error")
	}
}

func TestValidateRejectsNonPositiveTimeout(t *testing.T) {
	cfg := newValidConfig()
	cfg.RequestTimeoutSeconds = 0

	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() expected non-positive timeout error")
	}
}

func TestValidateRejectsInvalidURLScheme(t *testing.T) {
	cfg := newValidConfig()
	cfg.BaseURL = "ftp://example.com"

	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() expected invalid scheme error")
	}
}

func TestLoadConfigRejectsBlankFilters(t *testing.T) {
	fields := []string{"enabled_tools", "disabled_tools", "enabled_domains", "disabled_domains"}
	for _, field := range fields {
		t.Setenv("YUNXIAO_MCP_"+strings.ToUpper(field), "")
	}
	for _, field := range fields {
		t.Run(field+"/yaml", func(t *testing.T) {
			path := writeFilterConfig(t, field+`: ["", "  "]`)
			_, err := LoadConfig(path, nil)
			if err == nil || err.Error() != field+" contains no names" {
				t.Fatalf("unexpected validation result: %v", err)
			}
		})
		t.Run(field+"/env", func(t *testing.T) {
			path := writeFilterConfig(t, filterYAML)
			t.Setenv("YUNXIAO_MCP_"+strings.ToUpper(field), " ,\t,")
			_, err := LoadConfig(path, nil)
			if err == nil || err.Error() != field+" contains no names" {
				t.Fatalf("unexpected validation result: %v", err)
			}
		})
	}
}

func TestLoadConfigEmptyFilterEnvPreservesFile(t *testing.T) {
	t.Setenv("YUNXIAO_MCP_ENABLED_TOOLS", "")
	t.Setenv("YUNXIAO_MCP_DISABLED_TOOLS", "")
	t.Setenv("YUNXIAO_MCP_ENABLED_DOMAINS", "")
	t.Setenv("YUNXIAO_MCP_DISABLED_DOMAINS", "")

	cfg, err := LoadConfig(writeFilterConfig(t, filterYAML), viper.New())
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if got, want := cfg.DisabledTools, []string{"list_organizations"}; !equalStrings(got, want) {
		t.Fatalf("DisabledTools = %#v, want %#v", got, want)
	}
	if got, want := cfg.EnabledDomains, []string{"platform"}; !equalStrings(got, want) {
		t.Fatalf("EnabledDomains = %#v, want %#v", got, want)
	}
}

func TestLoadConfigNamedFilterEnvOverridesFile(t *testing.T) {
	t.Setenv("YUNXIAO_MCP_DISABLED_TOOLS", ", get_current_user ,")
	t.Setenv("YUNXIAO_MCP_ENABLED_DOMAINS", "projex")

	cfg, err := LoadConfig(writeFilterConfig(t, filterYAML), viper.New())
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if got, want := cfg.DisabledTools, []string{"get_current_user"}; !equalStrings(got, want) {
		t.Fatalf("DisabledTools = %#v, want %#v", got, want)
	}
	if got, want := cfg.EnabledDomains, []string{"projex"}; !equalStrings(got, want) {
		t.Fatalf("EnabledDomains = %#v, want %#v", got, want)
	}
	if got, want := cfg.EnabledTools, []string{"get_current_user"}; !equalStrings(got, want) {
		t.Fatalf("EnabledTools = %#v, want %#v", got, want)
	}
}

const filterYAML = `
enabled_tools:
  - get_current_user
disabled_tools:
  - list_organizations
enabled_domains:
  - platform
disabled_domains:
  - codeup
`

func writeFilterConfig(t *testing.T, content string) string {
	t.Helper()
	configPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(configPath, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return configPath
}

func TestBlankOnlyKeepsExplicitEmptyDistinct(t *testing.T) {
	if BlankOnly(nil) || BlankOnly([]string{}) {
		t.Fatal("empty lists should be valid")
	}
	if !BlankOnly([]string{" ", "\t", ""}) {
		t.Fatal("expected a nonempty list of blank names")
	}
	if BlankOnly([]string{" get_current_user ", ""}) {
		t.Fatal("a list with a name should be valid")
	}
}

func equalStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func TestLoadConfigNormalizesToolFilters(t *testing.T) {
	t.Setenv("YUNXIAO_MCP_ENABLED_TOOLS", "")
	t.Setenv("YUNXIAO_MCP_DISABLED_TOOLS", "")
	path := writeFilterConfig(t, `
enabled_tools: [" get_current_user ", "", "list_organizations"]
disabled_tools: []
`)

	cfg, err := LoadConfig(path, nil)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if len(cfg.DisabledTools) != 0 {
		t.Fatalf("DisabledTools = %#v, want an empty list", cfg.DisabledTools)
	}
	if !equalStrings(cfg.EnabledTools, []string{"get_current_user", "list_organizations"}) {
		t.Fatalf("EnabledTools = %#v", cfg.EnabledTools)
	}
}

func TestLoadConfigUsesNewViperWhenNil(t *testing.T) {
	t.Setenv("YUNXIAO_MCP_ACCESS_TOKEN", "")
	t.Setenv("YUNXIAO_MCP_BASE_URL", "")
	t.Setenv("YUNXIAO_MCP_INSECURE_SKIP_TLS_VERIFY", "")
	t.Setenv("YUNXIAO_ACCESS_TOKEN", "")
	t.Setenv("YUNXIAO_API_BASE_URL", "")

	cfg, err := LoadConfig("", nil)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if cfg.BaseURL != DefaultBaseURL {
		t.Fatalf("BaseURL = %q, want %q", cfg.BaseURL, DefaultBaseURL)
	}
	if cfg.LogLevel != "info" {
		t.Fatalf("LogLevel = %q, want info", cfg.LogLevel)
	}
	if cfg.InsecureSkipTLSVerify {
		t.Fatal("InsecureSkipTLSVerify = true, want false")
	}
}

func TestLoadConfigReturnsErrorForMissingConfigFile(t *testing.T) {
	_, err := LoadConfig(filepath.Join(t.TempDir(), "nonexistent.yaml"), viper.New())
	if err == nil {
		t.Fatal("LoadConfig() expected error for missing config file")
	}
}

func TestLoadConfigReturnsErrorForInvalidValidation(t *testing.T) {
	v := viper.New()
	v.Set("port", -1)
	_, err := LoadConfig("", v)
	if err == nil {
		t.Fatal("LoadConfig() expected validation error")
	}
}
