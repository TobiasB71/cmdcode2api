package app

import (
	"os"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestDefaultConfigHasExcludeModels(t *testing.T) {
	cfg, err := defaultConfig()
	if err != nil {
		t.Fatalf("defaultConfig error: %v", err)
	}
	want := []string{"gpt-", "claude-", "gemini-"}
	if len(cfg.ExcludeModels) != len(want) {
		t.Fatalf("len(ExcludeModels) = %d, want %d", len(cfg.ExcludeModels), len(want))
	}
	for i, v := range want {
		if cfg.ExcludeModels[i] != v {
			t.Fatalf("ExcludeModels[%d] = %q, want %q", i, cfg.ExcludeModels[i], v)
		}
	}
}

func TestDefaultConfigUsesLocalhost(t *testing.T) {
	cfg, err := defaultConfig()
	if err != nil {
		t.Fatalf("defaultConfig error: %v", err)
	}
	if cfg.Host != "localhost" {
		t.Fatalf("host = %q", cfg.Host)
	}
	if cfg.Port != 11434 {
		t.Fatalf("port = %d", cfg.Port)
	}
}

func TestLoadConfigExcludeModels(t *testing.T) {
	yamlData := "exclude_models:\n  - gpt-\n  - claude-\n  - gemini-\n"
	var cfg Config
	if err := yaml.Unmarshal([]byte(yamlData), &cfg); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	want := []string{"gpt-", "claude-", "gemini-"}
	if len(cfg.ExcludeModels) != len(want) {
		t.Fatalf("len(ExcludeModels) = %d, want %d", len(cfg.ExcludeModels), len(want))
	}
	for i := range want {
		if cfg.ExcludeModels[i] != want[i] {
			t.Fatalf("ExcludeModels[%d] = %q, want %q", i, cfg.ExcludeModels[i], want[i])
		}
	}
}

func TestLoadConfigNoExcludeModels(t *testing.T) {
	yamlData := "host: localhost\nport: 11434\n"
	var cfg Config
	if err := yaml.Unmarshal([]byte(yamlData), &cfg); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	if cfg.ExcludeModels != nil {
		t.Fatalf("ExcludeModels = %v, want nil", cfg.ExcludeModels)
	}
}

func TestLoadConfigEmptyExcludeModels(t *testing.T) {
	yamlData := "exclude_models: []\n"
	var cfg Config
	if err := yaml.Unmarshal([]byte(yamlData), &cfg); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	if len(cfg.ExcludeModels) != 0 {
		t.Fatalf("len(ExcludeModels) = %d, want 0", len(cfg.ExcludeModels))
	}
}

func TestWriteConfigTemplateIncludesDefaultExclusionComment(t *testing.T) {
	cfg, err := defaultConfig()
	if err != nil {
		t.Fatalf("defaultConfig: %v", err)
	}
	tmp := t.TempDir() + "/config.yaml"
	if err := writeConfigTemplate(tmp, cfg); err != nil {
		t.Fatalf("writeConfigTemplate: %v", err)
	}
	data, err := os.ReadFile(tmp)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "# exclude_models is enabled by default") {
		t.Fatalf("missing default exclusion comment in:\n%s", content)
	}
	if strings.Contains(content, "# exclude_models:") {
		t.Fatalf("template should not include a duplicate commented exclude_models key:\n%s", content)
	}
	if !strings.Contains(content, "exclude_models:\n    - gpt-") {
		t.Fatalf("missing active default exclude_models in:\n%s", content)
	}
	if !strings.Contains(content, cfg.APIKeys[0].Key) {
		t.Fatalf("missing client key in:\n%s", content)
	}
	if strings.Contains(content, "api_key:") {
		t.Fatalf("fresh template must not contain the legacy api_key field:\n%s", content)
	}
}

func TestWriteConfigTemplateDefaultExclusionLoadsActive(t *testing.T) {
	cfg, err := defaultConfig()
	if err != nil {
		t.Fatalf("defaultConfig: %v", err)
	}
	tmp := t.TempDir() + "/config.yaml"
	if err := writeConfigTemplate(tmp, cfg); err != nil {
		t.Fatalf("writeConfigTemplate: %v", err)
	}
	loaded, err := loadConfig(tmp)
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	want := []string{"gpt-", "claude-", "gemini-"}
	if len(loaded.ExcludeModels) != len(want) {
		t.Fatalf("len(ExcludeModels) = %d, want %d", len(loaded.ExcludeModels), len(want))
	}
	for i := range want {
		if loaded.ExcludeModels[i] != want[i] {
			t.Fatalf("ExcludeModels[%d] = %q, want %q", i, loaded.ExcludeModels[i], want[i])
		}
	}
}

func TestNoAuthConfigYAMLAndRuntimeFlagsNotPersisted(t *testing.T) {
	var cfg Config
	if err := yaml.Unmarshal([]byte("no_auth: true\n"), &cfg); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	if !cfg.NoAuth || !cfg.AuthDisabled() {
		t.Fatalf("NoAuth=%v AuthDisabled=%v, want true/true", cfg.NoAuth, cfg.AuthDisabled())
	}

	tmp := t.TempDir() + "/config.yaml"
	runtimeOnly := &Config{
		Host:              "localhost",
		Port:              11434,
		noAuthRuntime:     true,
		allowRemoteNoAuth: true,
	}
	if !runtimeOnly.AuthDisabled() {
		t.Fatal("AuthDisabled() should be true when noAuthRuntime is set")
	}
	if err := saveConfig(tmp, runtimeOnly); err != nil {
		t.Fatalf("saveConfig: %v", err)
	}
	data, err := os.ReadFile(tmp)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	content := string(data)
	if strings.Contains(content, "no_auth") || strings.Contains(content, "allow_remote_no_auth") {
		t.Fatalf("runtime no-auth flags must not be persisted to config.yaml:\n%s", content)
	}

	loaded, err := loadConfig(tmp)
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if loaded.NoAuth || loaded.AuthDisabled() {
		t.Fatalf("loaded NoAuth=%v AuthDisabled=%v, want false/false", loaded.NoAuth, loaded.AuthDisabled())
	}
}

func TestAgentSessionPassthroughConfig(t *testing.T) {
	var disabled Config
	if got := disabled.AgentSessionPassthroughHeaders(); got != nil {
		t.Fatalf("disabled passthrough headers = %v, want nil", got)
	}

	var loaded Config
	yamlData := "passthru_agent_sessions: true\nagent_session_headers:\n  - X-My-Agent-Session\n  - x-conversation-id\n  - \"X-Bad,Comma\"\n  - \"X-Bad\\nNewline\"\n  - \"X Bad Space\"\n"
	if err := yaml.Unmarshal([]byte(yamlData), &loaded); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	if !loaded.PassthruAgentSessions {
		t.Fatal("PassthruAgentSessions = false, want true")
	}

	got := loaded.AgentSessionPassthroughHeaders()
	has := func(name string) bool {
		for _, h := range got {
			if strings.EqualFold(h, name) {
				return true
			}
		}
		return false
	}
	for _, want := range []string{"session_id", "x-claude-code-session-id", "X-My-Agent-Session", "x-conversation-id"} {
		if !has(want) {
			t.Errorf("headers %v missing %q", got, want)
		}
	}
	for _, bad := range []string{"X-Bad,Comma", "X-Bad\nNewline", "X Bad Space", "X-Bad"} {
		if has(bad) {
			t.Errorf("headers %v contain invalid name %q", got, bad)
		}
	}
	seen := map[string]bool{}
	for _, h := range got {
		key := strings.ToLower(h)
		if seen[key] {
			t.Errorf("duplicate header %q in %v", h, got)
		}
		seen[key] = true
	}
	// Defaults plus one extra unique custom header (x-conversation-id dedupes).
	if len(got) != len(defaultAgentSessionHeaders)+1 {
		t.Errorf("len(headers) = %d, want %d", len(got), len(defaultAgentSessionHeaders)+1)
	}
}
