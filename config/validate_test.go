package config

import (
	"os"
	"strings"
	"testing"
)

// writeConfigYAML writes a config file into root and returns root.
func writeConfigYAML(t *testing.T, root, yaml string) string {
	t.Helper()

	if err := os.MkdirAll(GetConfigDir(root), 0o755); err != nil {
		t.Fatalf("mkdir config dir: %v", err)
	}

	if err := os.WriteFile(GetConfigPath(root), []byte(yaml), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	return root
}

func TestLoad_UnknownOptionIsRejected(t *testing.T) {
	root := writeConfigYAML(t, t.TempDir(),
		"trace:\n  enabled_languages:\n    - .go\n  exclude_patterns:\n    - .pb.go\n")

	_, err := Load(root)
	if err == nil || !strings.Contains(err.Error(), "trace.exclude_patterns is not a known option") {
		t.Fatalf("Load() error = %v, want unknown option trace.exclude_patterns", err)
	}
}

func TestLoad_UnknownOptionInsideListItemIsRejected(t *testing.T) {
	root := writeConfigYAML(t, t.TempDir(),
		"search:\n  boost:\n    enabled: true\n    penalties:\n      - pattern: _test.go\n        factorr: 0.5\n")

	_, err := Load(root)
	if err == nil || !strings.Contains(err.Error(), "search.boost.penalties[0].factorr is not a known option") {
		t.Fatalf("Load() error = %v, want unknown option search.boost.penalties[0].factorr", err)
	}
}

func TestLoad_MergedKeysAreNotUnknownOptions(t *testing.T) {
	root := writeConfigYAML(t, t.TempDir(), `framework_processing:
  frameworks:
    vue: &enabled
      enabled: true
    svelte:
      <<: *enabled
      enabled: false
`)

	if _, err := Load(root); err != nil {
		t.Fatalf("Load() error = %v, want nil for keys merged from an anchor", err)
	}
}

func TestLoad_ReportsEveryProblem(t *testing.T) {
	root := writeConfigYAML(t, t.TempDir(), `embedder:
  provider: ollamaa
watch:
  rpg_persist_interval_ms: 5
trace:
  exclude_patterns: []
`)

	_, err := Load(root)
	if err == nil {
		t.Fatal("Load() error = nil, want invalid configuration")
	}

	for _, want := range []string{
		"invalid configuration (" + GetConfigPath(root) + "):",
		`embedder.provider must be one of: ollama, lmstudio, openai, synthetic, openrouter, requesty; got "ollamaa"`,
		"watch.rpg_persist_interval_ms must be >= 200, got 5",
		"trace.exclude_patterns is not a known option",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Load() error = %v, want it to contain %q", err, want)
		}
	}
}

func TestLoad_OptionValues(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		wantErr string // empty means the config is valid
	}{
		{name: "provider ollama", yaml: "embedder:\n  provider: ollama\n"},
		{name: "provider lmstudio", yaml: "embedder:\n  provider: lmstudio\n"},
		{name: "provider openai", yaml: "embedder:\n  provider: openai\n"},
		{name: "provider synthetic", yaml: "embedder:\n  provider: synthetic\n"},
		{name: "provider openrouter", yaml: "embedder:\n  provider: openrouter\n"},
		{name: "provider requesty", yaml: "embedder:\n  provider: requesty\n"},
		{name: "provider outside the set", yaml: "embedder:\n  provider: ollamaa\n",
			wantErr: `embedder.provider must be one of: ollama, lmstudio, openai, synthetic, openrouter, requesty; got "ollamaa"`},
		{name: "provider is case-sensitive", yaml: "embedder:\n  provider: Ollama\n",
			wantErr: `embedder.provider must be one of: ollama, lmstudio, openai, synthetic, openrouter, requesty; got "Ollama"`},
		{name: "backend gob", yaml: "store:\n  backend: gob\n"},
		{name: "backend postgres", yaml: "store:\n  backend: postgres\n"},
		{name: "backend qdrant", yaml: "store:\n  backend: qdrant\n"},
		{name: "backend outside the set", yaml: "store:\n  backend: sqlite\n",
			wantErr: `store.backend must be one of: gob, postgres, qdrant; got "sqlite"`},
		{name: "strategy fixed", yaml: "chunking:\n  strategy: fixed\n"},
		{name: "strategy ast", yaml: "chunking:\n  strategy: ast\n"},
		{name: "strategy outside the set", yaml: "chunking:\n  strategy: syntax-tree\n",
			wantErr: `chunking.strategy must be one of: fixed, ast; got "syntax-tree"`},
		{name: "framework mode auto", yaml: "framework_processing:\n  mode: auto\n"},
		{name: "framework mode require", yaml: "framework_processing:\n  mode: require\n"},
		{name: "framework mode off", yaml: "framework_processing:\n  mode: off\n"},
		{name: "framework mode outside the set", yaml: "framework_processing:\n  mode: strict\n",
			wantErr: `framework_processing.mode must be one of: auto, require, off; got "strict"`},
		{name: "options left unset take their defaults", yaml: "version: 1\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(writeConfigYAML(t, t.TempDir(), tt.yaml))
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Load() error = %v, want nil", err)
				}

				return
			}

			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Load() error = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestLoad_CustomExtensionsWithoutLeadingDotAreRejected(t *testing.T) {
	root := writeConfigYAML(t, t.TempDir(), "chunking:\n  custom_extensions:\n    - .tengo\n    - \"  .TENGO \"\n    - foo\n    - \"\"\n")

	_, err := Load(root)
	for _, want := range []string{
		`chunking.custom_extensions[2] must start with a dot (".tengo"), got "foo"`,
		`chunking.custom_extensions[3] must start with a dot (".tengo"), got ""`,
	} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Load() error = %v, want it to contain %q", err, want)
		}
	}

	for _, accepted := range []string{"custom_extensions[0]", "custom_extensions[1]"} {
		if err != nil && strings.Contains(err.Error(), accepted) {
			t.Errorf("Load() error = %v; entry %s is normalized by the scanner and must be accepted", err, accepted)
		}
	}
}

func TestLoad_TraceLanguagesMustMatchFileExtensions(t *testing.T) {
	root := writeConfigYAML(t, t.TempDir(), "trace:\n  enabled_languages:\n    - .go\n    - go\n    - .GO\n    - .ts\n")

	_, err := Load(root)
	for _, want := range []string{
		`trace.enabled_languages[1] must be a lowercase extension with a leading dot (".go"), got "go"`,
		`trace.enabled_languages[2] must be a lowercase extension with a leading dot (".go"), got ".GO"`,
	} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Load() error = %v, want it to contain %q", err, want)
		}
	}

	for _, accepted := range []string{"enabled_languages[0]", "enabled_languages[3]"} {
		if err != nil && strings.Contains(err.Error(), accepted) {
			t.Errorf("Load() error = %v; entry %s is written the way the scanner compares extensions", err, accepted)
		}
	}
}
