package config

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yoanbernabeu/grepai/internal/fileutil"
)

func TestCopyFileIfExists(t *testing.T) {
	t.Run("copies existing file", func(t *testing.T) {
		dir := t.TempDir()
		src := filepath.Join(dir, "src.txt")
		dst := filepath.Join(dir, "dst.txt")

		if err := os.WriteFile(src, []byte("hello"), 0644); err != nil {
			t.Fatalf("write src.txt: %v", err)
		}

		err := copyFileIfExists(src, dst)
		if err != nil {
			t.Fatalf("copyFileIfExists failed: %v", err)
		}

		data, _ := os.ReadFile(dst)
		if string(data) != "hello" {
			t.Errorf("expected 'hello', got %q", string(data))
		}
	})

	t.Run("returns nil for missing file", func(t *testing.T) {
		dir := t.TempDir()

		err := copyFileIfExists(filepath.Join(dir, "nope"), filepath.Join(dir, "dst"))
		if err != nil {
			t.Fatalf("expected nil error for missing file, got: %v", err)
		}
	})
}

func TestEnsureGitignoreEntry(t *testing.T) {
	t.Run("creates gitignore if missing", func(t *testing.T) {
		dir := t.TempDir()
		ensureGitignoreEntry(dir, ".grepai/")

		data, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
		if err != nil {
			t.Fatalf("failed to read .gitignore: %v", err)
		}

		if !strings.Contains(string(data), ".grepai/") {
			t.Error("expected .grepai/ in .gitignore")
		}
	})

	t.Run("appends to existing gitignore", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("node_modules\n"), 0644); err != nil {
			t.Fatalf("write .gitignore: %v", err)
		}

		ensureGitignoreEntry(dir, ".grepai/")

		data, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
		if !strings.Contains(string(data), "node_modules") {
			t.Error("expected existing entries preserved")
		}

		if !strings.Contains(string(data), ".grepai/") {
			t.Error("expected .grepai/ added")
		}
	})

	t.Run("adds newline before appending when missing trailing newline", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("node_modules"), 0644); err != nil {
			t.Fatalf("write .gitignore: %v", err)
		}

		ensureGitignoreEntry(dir, ".grepai/")

		data, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
		if err != nil {
			t.Fatalf("failed to read .gitignore: %v", err)
		}

		if string(data) != "node_modules\n.grepai/\n" {
			t.Errorf("unexpected .gitignore content: %q", string(data))
		}
	})
	t.Run("does not duplicate entry", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(".grepai/\n"), 0644); err != nil {
			t.Fatalf("write .gitignore: %v", err)
		}

		ensureGitignoreEntry(dir, ".grepai/")

		data, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))

		count := strings.Count(string(data), ".grepai/")
		if count != 1 {
			t.Errorf("expected 1 occurrence, got %d", count)
		}
	})
}

func TestAutoInitFromMainWorktree(t *testing.T) {
	t.Run("copies config and index files", func(t *testing.T) {
		mainDir := t.TempDir()
		worktreeDir := t.TempDir()

		// Set up main worktree .grepai/
		mainGrepai := filepath.Join(mainDir, ".grepai")
		if err := os.MkdirAll(mainGrepai, 0755); err != nil {
			t.Fatalf("create main .grepai dir: %v", err)
		}

		if err := os.WriteFile(filepath.Join(mainGrepai, "config.yaml"), []byte("version: 1\n"), 0644); err != nil {
			t.Fatalf("write config.yaml: %v", err)
		}

		if err := os.WriteFile(filepath.Join(mainGrepai, "index.gob"), []byte("index-data"), 0644); err != nil {
			t.Fatalf("write index.gob: %v", err)
		}

		if err := os.WriteFile(filepath.Join(mainGrepai, "symbols.gob"), []byte("symbol-data"), 0644); err != nil {
			t.Fatalf("write symbols.gob: %v", err)
		}

		err := autoInitFromMainWorktree(worktreeDir, mainDir)
		if err != nil {
			t.Fatalf("autoInitFromMainWorktree failed: %v", err)
		}

		// Verify files were copied
		localGrepai := filepath.Join(worktreeDir, ".grepai")
		if _, err := os.Stat(filepath.Join(localGrepai, "config.yaml")); os.IsNotExist(err) {
			t.Error("config.yaml not copied")
		}

		if _, err := os.Stat(filepath.Join(localGrepai, "index.gob")); os.IsNotExist(err) {
			t.Error("index.gob not copied")
		}

		if _, err := os.Stat(filepath.Join(localGrepai, "symbols.gob")); os.IsNotExist(err) {
			t.Error("symbols.gob not copied")
		}

		// Verify .gitignore was updated
		gitignore, err := os.ReadFile(filepath.Join(worktreeDir, ".gitignore"))
		if err != nil {
			t.Fatalf("failed to read .gitignore: %v", err)
		}

		if !strings.Contains(string(gitignore), ".grepai/") {
			t.Error(".grepai/ not added to .gitignore")
		}
	})

	t.Run("fails if config.yaml missing in main", func(t *testing.T) {
		mainDir := t.TempDir()
		worktreeDir := t.TempDir()

		// Main has .grepai/ but no config.yaml
		if err := os.MkdirAll(filepath.Join(mainDir, ".grepai"), 0755); err != nil {
			t.Fatalf("create main .grepai dir: %v", err)
		}

		err := autoInitFromMainWorktree(worktreeDir, mainDir)
		if err == nil {
			t.Error("expected error when config.yaml missing")
		}
	})
}

func TestAutoInitWorktreeSerializesCompleteSeedCopy(t *testing.T) {
	mainDir := t.TempDir()
	worktreeDir := t.TempDir()

	mainGrepai := filepath.Join(mainDir, ".grepai")
	if err := os.MkdirAll(mainGrepai, 0o755); err != nil {
		t.Fatal(err)
	}

	indexData := []byte("complete-vector-index")
	symbolData := []byte("complete-symbol-index")

	if err := os.WriteFile(filepath.Join(mainGrepai, "config.yaml"), []byte("version: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(mainGrepai, "index.gob"), indexData, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(mainGrepai, "symbols.gob"), symbolData, 0o644); err != nil {
		t.Fatal(err)
	}

	partialWritten := make(chan struct{})
	finishCopy := make(chan struct{})

	var blocked atomic.Bool

	barrierCopy := func(src, dst string) error {
		if filepath.Base(dst) == "index.gob" && blocked.CompareAndSwap(false, true) {
			if err := os.WriteFile(dst, indexData[:5], 0o600); err != nil {
				return err
			}

			close(partialWritten)
			<-finishCopy
		}

		return copyFileIfExists(src, dst)
	}

	firstDone := make(chan error, 1)
	go func() {
		firstDone <- autoInitFromMainWorktreeWithCopy(worktreeDir, mainDir, barrierCopy)
	}()

	<-partialWritten

	secondDone := make(chan error, 1)

	secondStarted := make(chan struct{})
	go func() {
		close(secondStarted)

		secondDone <- autoInitFromMainWorktree(worktreeDir, mainDir)
	}()

	<-secondStarted

	select {
	case err := <-secondDone:
		t.Fatalf("second initializer did not serialize with active copy: %v", err)
	default:
	}

	watcherLock, err := fileutil.AcquireProjectWriterLock(worktreeDir)
	if watcherLock != nil {
		watcherLock.Close()
		t.Fatal("competing watcher acquired lock while seed index was partial")
	}

	if _, ok := errors.AsType[*fileutil.ProjectWriterActiveError](err); !ok {
		t.Fatalf("competing watcher error = %T %v, want *ProjectWriterActiveError", err, err)
	}

	if Exists(worktreeDir) {
		t.Fatal("auto-init exposed config completion marker while seed index was partial")
	}

	close(finishCopy)

	if err := <-firstDone; err != nil {
		t.Fatalf("first initializer failed: %v", err)
	}

	if err := <-secondDone; err != nil {
		t.Fatalf("second initializer failed: %v", err)
	}

	for name, want := range map[string][]byte{"index.gob": indexData, "symbols.gob": symbolData} {
		got, err := os.ReadFile(filepath.Join(worktreeDir, ".grepai", name))
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s seed is partial: got=%q err=%v", name, got, err)
		}
	}
}

func TestAutoInitWorktreeRollsBackEveryFailedCopyStage(t *testing.T) {
	for _, stage := range []string{"index.gob", "symbols.gob", "config.yaml"} {
		t.Run(stage, func(t *testing.T) {
			mainDir := t.TempDir()
			worktreeDir := t.TempDir()

			mainGrepai := filepath.Join(mainDir, ".grepai")
			if err := os.MkdirAll(mainGrepai, 0o755); err != nil {
				t.Fatal(err)
			}

			for name, data := range map[string]string{"index.gob": "index", "symbols.gob": "symbols", "config.yaml": "version: 1\n"} {
				if err := os.WriteFile(filepath.Join(mainGrepai, name), []byte(data), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			fault := func(src, dst string) error {
				if filepath.Base(dst) == stage {
					if err := os.WriteFile(dst, []byte("partial"), 0o600); err != nil {
						return err
					}

					return errors.New("injected copy failure")
				}

				return copyFileIfExists(src, dst)
			}
			if err := autoInitFromMainWorktreeWithCopy(worktreeDir, mainDir, fault); err == nil {
				t.Fatal("auto-init succeeded despite injected failure")
			}

			if projectConfigIsValid(worktreeDir) {
				t.Fatal("failed auto-init published a valid completion marker")
			}

			for _, name := range []string{"index.gob", "symbols.gob", "config.yaml"} {
				if _, err := os.Stat(filepath.Join(worktreeDir, ".grepai", name)); !os.IsNotExist(err) {
					t.Fatalf("failed auto-init left %s: %v", name, err)
				}
			}

			entries, err := os.ReadDir(filepath.Join(worktreeDir, ".grepai"))
			if err != nil {
				t.Fatal(err)
			}

			for _, entry := range entries {
				if strings.Contains(entry.Name(), ".tmp-") {
					t.Fatalf("failed auto-init left temporary file %s", entry.Name())
				}
			}

			if err := autoInitFromMainWorktree(worktreeDir, mainDir); err != nil {
				t.Fatalf("retry failed: %v", err)
			}

			if !projectConfigIsValid(worktreeDir) {
				t.Fatal("retry did not publish valid config")
			}
		})
	}
}

// newGitWorktree creates a git repository with one commit and adds a linked
// worktree for it.
func newGitWorktree(t *testing.T) (mainDir, worktreeDir string) {
	t.Helper()
	root := t.TempDir()
	mainDir = filepath.Join(root, "main")
	worktreeDir = filepath.Join(root, "linked")

	if err := os.MkdirAll(mainDir, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(mainDir, "README.md"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, args := range [][]string{
		{"init"},
		{"config", "user.email", "test@example.com"},
		{"config", "user.name", "Test User"},
		{"add", "README.md"},
		{"commit", "-m", "init"},
		{"worktree", "add", worktreeDir, "-b", "feature/test"},
	} {
		cmd := exec.Command("git", append([]string{"-C", mainDir}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, out)
		}
	}

	return mainDir, worktreeDir
}

// TestFindProjectRootReportsInvalidMainWorktreeConfig covers the worktree
// fallback: when the config of the main worktree is broken, a command run
// inside a linked worktree names the problem instead of reporting no project.
func TestFindProjectRootReportsInvalidMainWorktreeConfig(t *testing.T) {
	mainDir, worktreeDir := newGitWorktree(t)
	if err := os.MkdirAll(GetConfigDir(mainDir), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(GetConfigPath(mainDir), []byte("trace:\n  exclude_patterns: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Chdir(worktreeDir)

	_, err := FindProjectRoot()
	if err == nil || !strings.Contains(err.Error(), "trace.exclude_patterns is not a known option") {
		t.Fatalf("FindProjectRoot() error = %v, want the problem of the main worktree config", err)
	}

	if _, statErr := os.Stat(GetConfigPath(worktreeDir)); !os.IsNotExist(statErr) {
		t.Fatalf("a config was written into the linked worktree although the copy was not allowed: %v", statErr)
	}
}

func TestAutoInitWorktreeReportsInvalidMainConfig(t *testing.T) {
	mainDir := t.TempDir()

	worktreeDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(mainDir, ".grepai"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(mainDir, ".grepai", "config.yaml"), []byte("trace:\n  exclude_patterns: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	err := autoInitFromMainWorktree(worktreeDir, mainDir)
	if err == nil || !strings.Contains(err.Error(), "trace.exclude_patterns is not a known option") {
		t.Fatalf("autoInitFromMainWorktree() error = %v, want the problem of the main worktree config", err)
	}

	if _, statErr := os.Stat(filepath.Join(worktreeDir, ".grepai", "config.yaml")); !os.IsNotExist(statErr) {
		t.Fatalf("invalid config was left behind in the worktree: %v", statErr)
	}
}

func TestAutoInitWorktreeDoesNotTreatInvalidConfigAsComplete(t *testing.T) {
	mainDir := t.TempDir()

	worktreeDir := t.TempDir()
	for _, root := range []string{mainDir, worktreeDir} {
		if err := os.MkdirAll(filepath.Join(root, ".grepai"), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	if err := os.WriteFile(filepath.Join(mainDir, ".grepai", "config.yaml"), []byte("version: 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(worktreeDir, ".grepai", "config.yaml"), []byte("watch: [broken\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := autoInitFromMainWorktree(worktreeDir, mainDir); err != nil {
		t.Fatalf("auto-init failed: %v", err)
	}

	if !projectConfigIsValid(worktreeDir) {
		t.Fatal("invalid completion marker was not replaced")
	}
}

func TestWatchConfig_WorktreeDiscoveryEnabled(t *testing.T) {
	boolPtr := func(v bool) *bool { return &v }

	cases := []struct {
		name string
		val  *bool
		want bool
	}{
		{name: "unset defaults to enabled", val: nil, want: true},
		{name: "explicit true", val: boolPtr(true), want: true},
		{name: "explicit false disables", val: boolPtr(false), want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := WatchConfig{DiscoverWorktrees: tc.val}
			if got := cfg.WorktreeDiscoveryEnabled(); got != tc.want {
				t.Fatalf("WorktreeDiscoveryEnabled() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestWatchConfig_DiscoverWorktreesSurvivesLoadSaveRoundTrip(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".grepai"), 0755); err != nil {
		t.Fatalf("MkdirAll failed: %v", err)
	}

	yaml := "embedder:\n  provider: ollama\nstore:\n  backend: gob\nwatch:\n  debounce_ms: 500\n  discover_worktrees: false\n"
	if err := os.WriteFile(filepath.Join(root, ".grepai", "config.yaml"), []byte(yaml), 0644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	// Explicit false must pass through YAML unmarshal...
	cfg, err := Load(root)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if cfg.Watch.WorktreeDiscoveryEnabled() {
		t.Fatal("expected discovery disabled after Load")
	}

	// ...and survive the watcher's own config rewrite (Save + Load).
	if err := cfg.Save(root); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	cfg2, err := Load(root)
	if err != nil {
		t.Fatalf("Load after Save failed: %v", err)
	}

	if cfg2.Watch.WorktreeDiscoveryEnabled() {
		t.Fatal("expected discover_worktrees: false to survive Save/Load round-trip")
	}
}
