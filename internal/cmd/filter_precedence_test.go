package cmd

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIFilterPrecedence(t *testing.T) {
	path := cliFilterConfig(t)
	tests := []struct {
		name              string
		args              []string
		wantUser          bool
		wantOrganizations bool
		onlyPlatform      bool
	}{
		{name: "empty environment keeps file", wantOrganizations: true, onlyPlatform: true},
		{name: "explicit empty flags clear file", args: []string{"--disabled-tools=", "--enable-domains="}, wantUser: true, wantOrganizations: true},
		{name: "mixed flags override file", args: []string{"--disabled-tools=, list_organizations ,", "--enable-domains= , platform ,"}, wantUser: true, onlyPlatform: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			summaries, err := listCLITools(t, path, tt.args...)
			if err != nil {
				t.Fatalf("Execute() error = %v", err)
			}
			names := make(map[string]bool)
			domains := make(map[string]bool)
			for _, tool := range summaries {
				names[tool.Name] = true
				domains[tool.Domain] = true
			}
			if got := names["get_current_user"]; got != tt.wantUser {
				t.Fatalf("get_current_user present = %v, want %v", got, tt.wantUser)
			}
			if got := names["list_organizations"]; got != tt.wantOrganizations {
				t.Fatalf("list_organizations present = %v, want %v", got, tt.wantOrganizations)
			}
			if (len(domains) == 1 && domains["platform"]) != tt.onlyPlatform {
				t.Fatalf("domains = %v, want only platform = %v", domains, tt.onlyPlatform)
			}
		})
	}
}

func TestCLIRejectsBlankFilters(t *testing.T) {
	path := cliFilterConfig(t)
	for _, tc := range []struct{ arg, field string }{
		{`--enabled-tools=""`, "enabled_tools"},
		{"--disabled-tools= ", "disabled_tools"},
		{"--enable-domains=,", "enabled_domains"},
		{"--disable-domains= ,\t", "disabled_domains"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			_, err := listCLITools(t, path, tc.arg)
			if want := tc.field + " contains no names"; err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("Execute(%q) error = %v, want %q", tc.arg, err, want)
			}
		})
	}
	t.Run("environment", func(t *testing.T) {
		t.Setenv("YUNXIAO_MCP_DISABLED_TOOLS", " ")
		_, err := listCLITools(t, path)
		if err == nil || !strings.Contains(err.Error(), "disabled_tools contains no names") {
			t.Fatalf("unexpected validation result: %v", err)
		}
	})
}

func cliFilterConfig(t *testing.T) string {
	t.Helper()
	for _, name := range []string{"ENABLED_TOOLS", "DISABLED_TOOLS", "ENABLED_DOMAINS", "DISABLED_DOMAINS"} {
		t.Setenv("YUNXIAO_MCP_"+name, "")
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	content := []byte("disabled_tools: [get_current_user]\nenabled_domains: [platform]\n")
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func listCLITools(t *testing.T, configPath string, flags ...string) ([]toolSummary, error) {
	t.Helper()
	var out bytes.Buffer
	command := NewYunxiaoCLI(IOStreams{Out: &out, ErrOut: io.Discard})
	args := append([]string{"--config", configPath}, flags...)
	command.SetArgs(append(args, "tools", "list", "--json"))
	if err := command.Execute(); err != nil {
		return nil, err
	}
	var summaries []toolSummary
	if err := json.Unmarshal(out.Bytes(), &summaries); err != nil {
		t.Fatalf("unmarshal stdout: %v\n%s", err, out.String())
	}
	return summaries, nil
}
