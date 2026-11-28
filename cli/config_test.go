package cli

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/yoanbernabeu/grepai/config"
)

// chdirProject makes dir the working directory for the rest of the test.
func chdirProject(t *testing.T, dir string) {
	t.Helper()
	prev, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir(%s): %v", dir, err)
	}
	t.Cleanup(func() { _ = os.Chdir(prev) })
}

// captureStdout returns what fn writes to os.Stdout.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	prev := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = prev }()

	fn()
	if err := w.Close(); err != nil {
		t.Fatalf("close pipe: %v", err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read pipe: %v", err)
	}
	return string(out)
}

func TestRunConfigValidate_reports_valid_config(t *testing.T) {
	projectRoot := t.TempDir()
	if err := config.DefaultConfig().Save(projectRoot); err != nil {
		t.Fatalf("save config: %v", err)
	}
	chdirProject(t, projectRoot)

	var err error
	out := captureStdout(t, func() { err = runConfigValidate(configValidateCmd, nil) })
	if err != nil {
		t.Fatalf("runConfigValidate() error = %v, want nil", err)
	}
	if !strings.Contains(out, "Configuration is valid") {
		t.Fatalf("runConfigValidate() printed %q, want it to report a valid configuration", out)
	}
}

func TestRunConfigValidate_rejects_invalid_config(t *testing.T) {
	projectRoot := t.TempDir()
	if err := os.MkdirAll(config.GetConfigDir(projectRoot), 0o755); err != nil {
		t.Fatalf("mkdir config dir: %v", err)
	}
	invalid := "watch:\n  debounce_ms: 500\n  rpg_persist_interval_ms: 5\n"
	if err := os.WriteFile(config.GetConfigPath(projectRoot), []byte(invalid), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	chdirProject(t, projectRoot)

	err := runConfigValidate(configValidateCmd, nil)
	if err == nil || !strings.Contains(err.Error(), "watch.rpg_persist_interval_ms must be >= 200, got 5") {
		t.Fatalf("runConfigValidate() error = %v, want the config problem", err)
	}
}

func TestRunConfigValidate_outside_project(t *testing.T) {
	chdirProject(t, t.TempDir())

	err := runConfigValidate(configValidateCmd, nil)
	if err == nil || !strings.Contains(err.Error(), "no grepai project found") {
		t.Fatalf("runConfigValidate() error = %v, want no grepai project found", err)
	}
}
