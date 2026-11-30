package indexer

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestSupportedExtensions(t *testing.T) {
	supported := []string{".go", ".js", ".ts", ".py", ".rs", ".java", ".cxx", ".hxx"}
	unsupported := []string{".exe", ".bin", ".png", ".jpg", ".mp3"}

	for _, ext := range supported {
		if !SupportedExtensions[ext] {
			t.Errorf("expected %s to be supported", ext)
		}
	}

	for _, ext := range unsupported {
		if SupportedExtensions[ext] {
			t.Errorf("expected %s to be unsupported", ext)
		}
	}
}

// TestScanner_SymlinkLeavingRootIsNotIndexed pins a security rule of the
// scanner: a symbolic link inside the project must not lead grepai to read
// and index a file from outside it. A relative link that stays inside is
// still followed.
func TestScanner_SymlinkLeavingRootIsNotIndexed(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()

	for path, content := range map[string]string{
		filepath.Join(root, "main.go"):      "package main\n",
		filepath.Join(outside, "secret.go"): "package secret // the text must not reach the index\n",
	} {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
	}

	if err := os.Symlink("main.go", filepath.Join(root, "alias.go")); err != nil {
		t.Skipf("cannot create a symbolic link here: %v", err)
	}

	if err := os.Symlink(filepath.Join(outside, "secret.go"), filepath.Join(root, "leak.go")); err != nil {
		t.Skipf("cannot create a symbolic link here: %v", err)
	}

	ignoreMatcher, err := NewIgnoreMatcher(root, []string{}, "")
	if err != nil {
		t.Fatalf("ignore matcher: %v", err)
	}

	files, skipped, err := NewScanner(root, ignoreMatcher).Scan()
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}

	paths := make([]string, 0, len(files))
	for _, f := range files {
		paths = append(paths, f.Path)
	}

	slices.Sort(paths)

	if want := []string{"alias.go", "main.go"}; !slices.Equal(paths, want) {
		t.Fatalf("Scan() paths = %v, want %v: a link out of the project must not be indexed", paths, want)
	}

	if want := []string{"leak.go (symbolic link not followed)"}; !slices.Equal(skipped, want) {
		t.Fatalf("Scan() skipped = %v, want %v", skipped, want)
	}

	if got, err := NewScanner(root, ignoreMatcher).ScanFile("leak.go"); err == nil {
		t.Fatalf("ScanFile(leak.go) content = %q, want an error", got.Content)
	}
}

func TestScanner_RelativePathsUseForwardSlash(t *testing.T) {
	tmpDir := t.TempDir()

	nested := filepath.Join(tmpDir, "pkg", "util")
	if err := os.MkdirAll(nested, 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	if err := os.WriteFile(filepath.Join(nested, "util.go"), []byte("package util\n"), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}

	ignoreMatcher, err := NewIgnoreMatcher(tmpDir, []string{}, "")
	if err != nil {
		t.Fatalf("ignore matcher: %v", err)
	}

	meta, _, err := NewScanner(tmpDir, ignoreMatcher).ScanMetadata()
	if err != nil {
		t.Fatalf("ScanMetadata: %v", err)
	}

	if len(meta) != 1 {
		t.Fatalf("expected 1 file, got %d", len(meta))
	}

	if meta[0].Path != "pkg/util/util.go" {
		t.Fatalf("ScanMetadata path = %q, want forward-slash pkg/util/util.go", meta[0].Path)
	}

	files, _, err := NewScanner(tmpDir, ignoreMatcher).Scan()
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}

	if len(files) != 1 || files[0].Path != "pkg/util/util.go" {
		t.Fatalf("Scan path = %#v, want pkg/util/util.go", files)
	}
}

func TestScanner_ScanCXXFiles(t *testing.T) {
	tmpDir := t.TempDir()
	for _, name := range []string{"source.cxx", "header.hxx"} {
		if err := os.WriteFile(filepath.Join(tmpDir, name), []byte("int example();\n"), 0644); err != nil {
			t.Fatalf("failed to create %s: %v", name, err)
		}
	}

	ignoreMatcher, err := NewIgnoreMatcher(tmpDir, []string{}, "")
	if err != nil {
		t.Fatalf("failed to create ignore matcher: %v", err)
	}

	files, _, err := NewScanner(tmpDir, ignoreMatcher).Scan()
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}

	if len(files) != 2 {
		t.Fatalf("expected .cxx and .hxx files to be scanned, got %d files", len(files))
	}

	metadata, _, err := NewScanner(tmpDir, ignoreMatcher).ScanMetadata()
	if err != nil {
		t.Fatalf("metadata scan failed: %v", err)
	}

	if len(metadata) != 2 {
		t.Fatalf("expected .cxx and .hxx files in metadata scan, got %d files", len(metadata))
	}
}

func TestScanner_Scan(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test files
	goFile := filepath.Join(tmpDir, "main.go")

	err := os.WriteFile(goFile, []byte("package main\n\nfunc main() {}"), 0644)
	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	jsFile := filepath.Join(tmpDir, "app.js")

	err = os.WriteFile(jsFile, []byte("console.log('hello');"), 0644)
	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Create ignore matcher
	ignoreMatcher, err := NewIgnoreMatcher(tmpDir, []string{}, "")
	if err != nil {
		t.Fatalf("failed to create ignore matcher: %v", err)
	}

	scanner := NewScanner(tmpDir, ignoreMatcher)

	files, skipped, err := scanner.Scan()
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}

	if len(files) != 2 {
		t.Errorf("expected 2 files, got %d", len(files))
	}

	if len(skipped) != 0 {
		t.Errorf("expected 0 skipped files, got %d", len(skipped))
	}

	// Verify file info
	for _, file := range files {
		if file.Path == "" {
			t.Error("file path should not be empty")
		}

		if file.Hash == "" {
			t.Error("file hash should not be empty")
		}

		if file.Content == "" {
			t.Error("file content should not be empty")
		}
	}
}

func TestScanner_ScanMetadata(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test files
	goFile := filepath.Join(tmpDir, "main.go")
	if err := os.WriteFile(goFile, []byte("package main\n\nfunc main() {}"), 0644); err != nil {
		t.Fatalf("failed to create go file: %v", err)
	}

	minifiedJS := filepath.Join(tmpDir, "app.min.js")
	if err := os.WriteFile(minifiedJS, []byte("console.log('minified');"), 0644); err != nil {
		t.Fatalf("failed to create minified file: %v", err)
	}

	ignoreMatcher, err := NewIgnoreMatcher(tmpDir, []string{}, "")
	if err != nil {
		t.Fatalf("failed to create ignore matcher: %v", err)
	}

	scanner := NewScanner(tmpDir, ignoreMatcher)

	files, skipped, err := scanner.ScanMetadata()
	if err != nil {
		t.Fatalf("scan metadata failed: %v", err)
	}

	if len(files) != 1 {
		t.Fatalf("expected 1 metadata file, got %d", len(files))
	}

	if files[0].Path != "main.go" {
		t.Fatalf("expected path main.go, got %s", files[0].Path)
	}

	if files[0].Size == 0 {
		t.Fatal("expected metadata to include file size")
	}

	if files[0].ModTime == 0 {
		t.Fatal("expected metadata to include modtime")
	}

	if len(skipped) != 1 {
		t.Fatalf("expected 1 skipped file, got %d", len(skipped))
	}
}

func TestScanner_IgnoreBinaryFiles(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a binary file (contains null bytes)
	binaryFile := filepath.Join(tmpDir, "binary.go")

	err := os.WriteFile(binaryFile, []byte("package main\x00\x00\x00"), 0644)
	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	ignoreMatcher, err := NewIgnoreMatcher(tmpDir, []string{}, "")
	if err != nil {
		t.Fatalf("failed to create ignore matcher: %v", err)
	}

	scanner := NewScanner(tmpDir, ignoreMatcher)

	files, _, err := scanner.Scan()
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}

	if len(files) != 0 {
		t.Errorf("expected 0 files (binary should be ignored), got %d", len(files))
	}
}

func TestScanner_IgnoreUnsupportedExtensions(t *testing.T) {
	tmpDir := t.TempDir()

	// Create unsupported file
	pngFile := filepath.Join(tmpDir, "image.png")

	err := os.WriteFile(pngFile, []byte("fake png data"), 0644)
	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	ignoreMatcher, err := NewIgnoreMatcher(tmpDir, []string{}, "")
	if err != nil {
		t.Fatalf("failed to create ignore matcher: %v", err)
	}

	scanner := NewScanner(tmpDir, ignoreMatcher)

	files, _, err := scanner.Scan()
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}

	if len(files) != 0 {
		t.Errorf("expected 0 files (unsupported extension), got %d", len(files))
	}
}

func TestScanner_ScanFile(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test file
	testFile := filepath.Join(tmpDir, "test.go")
	content := "package main\n\nfunc main() {}"

	err := os.WriteFile(testFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	ignoreMatcher, err := NewIgnoreMatcher(tmpDir, []string{}, "")
	if err != nil {
		t.Fatalf("failed to create ignore matcher: %v", err)
	}

	scanner := NewScanner(tmpDir, ignoreMatcher)

	fileInfo, err := scanner.ScanFile("test.go")
	if err != nil {
		t.Fatalf("scan file failed: %v", err)
	}

	if fileInfo == nil {
		t.Fatal("expected file info, got nil")
	}

	if fileInfo.Path != "test.go" {
		t.Errorf("expected path 'test.go', got '%s'", fileInfo.Path)
	}

	if fileInfo.Content != content {
		t.Error("content mismatch")
	}
}

func TestContainsNull(t *testing.T) {
	tests := []struct {
		data     []byte
		expected bool
	}{
		{[]byte("hello world"), false},
		{[]byte("hello\x00world"), true},
		{[]byte{}, false},
		{[]byte{0}, true},
	}

	for _, tt := range tests {
		result := containsNull(tt.data)
		if result != tt.expected {
			t.Errorf("containsNull(%v) = %v, expected %v", tt.data, result, tt.expected)
		}
	}
}

func TestHashFile(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")

	err := os.WriteFile(testFile, []byte("test content"), 0644)
	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	hash1, err := HashFile(testFile)
	if err != nil {
		t.Fatalf("failed to hash file: %v", err)
	}

	if hash1 == "" {
		t.Error("hash should not be empty")
	}

	// Same content should produce same hash
	hash2, err := HashFile(testFile)
	if err != nil {
		t.Fatalf("failed to hash file: %v", err)
	}

	if hash1 != hash2 {
		t.Error("same file should produce same hash")
	}
}

func TestIsMinifiedFile(t *testing.T) {
	tests := []struct {
		path     string
		expected bool
	}{
		{"jquery.min.js", true},
		{"styles.min.css", true},
		{"app.bundle.js", true},
		{"main.bundle.css", true},
		{"JQUERY.MIN.JS", true},  // Case insensitive
		{"App.Bundle.CSS", true}, // Case insensitive
		{"app.js", false},
		{"styles.css", false},
		{"minified.js", false},          // "min" in name but not pattern
		{"bundle.go", false},            // "bundle" in name but not pattern
		{"src/lib/jquery.min.js", true}, // With path
	}

	for _, tt := range tests {
		result := isMinifiedFile(tt.path)
		if result != tt.expected {
			t.Errorf("isMinifiedFile(%q) = %v, expected %v", tt.path, result, tt.expected)
		}
	}
}

func TestScanner_SkipsMinifiedFiles(t *testing.T) {
	tmpDir := t.TempDir()

	// Create regular JS file
	regularJS := filepath.Join(tmpDir, "app.js")

	err := os.WriteFile(regularJS, []byte("console.log('regular');"), 0644)
	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Create minified JS file
	minifiedJS := filepath.Join(tmpDir, "app.min.js")

	err = os.WriteFile(minifiedJS, []byte("console.log('minified');"), 0644)
	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Create bundle JS file
	bundleJS := filepath.Join(tmpDir, "app.bundle.js")

	err = os.WriteFile(bundleJS, []byte("console.log('bundle');"), 0644)
	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	ignoreMatcher, err := NewIgnoreMatcher(tmpDir, []string{}, "")
	if err != nil {
		t.Fatalf("failed to create ignore matcher: %v", err)
	}

	scanner := NewScanner(tmpDir, ignoreMatcher)

	files, skipped, err := scanner.Scan()
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}

	// Should only have the regular JS file
	if len(files) != 1 {
		t.Errorf("expected 1 file (regular js), got %d", len(files))
	}

	if len(files) > 0 && files[0].Path != "app.js" {
		t.Errorf("expected 'app.js', got '%s'", files[0].Path)
	}

	// Should have 2 skipped files (minified)
	if len(skipped) != 2 {
		t.Errorf("expected 2 skipped files, got %d: %v", len(skipped), skipped)
	}
}

func TestScanner_ScanFile_SkipsMinified(t *testing.T) {
	tmpDir := t.TempDir()

	// Create minified file
	minifiedJS := filepath.Join(tmpDir, "jquery.min.js")

	err := os.WriteFile(minifiedJS, []byte("minified content"), 0644)
	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	ignoreMatcher, err := NewIgnoreMatcher(tmpDir, []string{}, "")
	if err != nil {
		t.Fatalf("failed to create ignore matcher: %v", err)
	}

	scanner := NewScanner(tmpDir, ignoreMatcher)

	fileInfo, err := scanner.ScanFile("jquery.min.js")
	if err != nil {
		t.Fatalf("scan file failed: %v", err)
	}

	// Should return nil for minified files
	if fileInfo != nil {
		t.Error("expected nil for minified file, got file info")
	}
}

func TestScanner_CustomExtensions(t *testing.T) {
	tmpDir := t.TempDir()

	// File with a custom extension that's not in SupportedExtensions.
	tengoFile := filepath.Join(tmpDir, "workflow.tengo")
	if err := os.WriteFile(tengoFile, []byte(`fmt := import("fmt")`+"\n"+`fmt.println("hello")`+"\n"), 0644); err != nil {
		t.Fatalf("failed to create tengo file: %v", err)
	}

	// File with an unrecognized extension that should remain unsupported.
	unknownFile := filepath.Join(tmpDir, "data.xyz")
	if err := os.WriteFile(unknownFile, []byte("ignored"), 0644); err != nil {
		t.Fatalf("failed to create xyz file: %v", err)
	}

	// File with a built-in supported extension to confirm coexistence.
	goFile := filepath.Join(tmpDir, "main.go")
	if err := os.WriteFile(goFile, []byte("package main"), 0644); err != nil {
		t.Fatalf("failed to create go file: %v", err)
	}

	ignoreMatcher, err := NewIgnoreMatcher(tmpDir, []string{}, "")
	if err != nil {
		t.Fatalf("failed to create ignore matcher: %v", err)
	}

	// Without custom extensions: only main.go indexed.
	scanner := NewScanner(tmpDir, ignoreMatcher)

	files, _, err := scanner.Scan()
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}

	if len(files) != 1 || filepath.Base(files[0].Path) != "main.go" {
		t.Errorf("baseline scan expected only main.go, got %+v", files)
	}

	// With ".tengo" added: main.go + workflow.tengo (xyz still skipped).
	scanner = NewScanner(tmpDir, ignoreMatcher).
		WithCustomExtensions([]string{".tengo"})

	files, _, err = scanner.Scan()
	if err != nil {
		t.Fatalf("scan with custom ext failed: %v", err)
	}

	got := make(map[string]bool)
	for _, f := range files {
		got[filepath.Base(f.Path)] = true
	}

	if !got["main.go"] || !got["workflow.tengo"] {
		t.Errorf("expected main.go + workflow.tengo, got %v", got)
	}

	if got["data.xyz"] {
		t.Error("data.xyz should not have been indexed")
	}
}

func TestScanner_WithCustomExtensions_Normalizes(t *testing.T) {
	tmpDir := t.TempDir()

	// Both uppercase and lowercase variants of the file extension.
	upper := filepath.Join(tmpDir, "module.TENGO")
	if err := os.WriteFile(upper, []byte("upper"), 0644); err != nil {
		t.Fatalf("failed to create upper file: %v", err)
	}

	ignoreMatcher, err := NewIgnoreMatcher(tmpDir, []string{}, "")
	if err != nil {
		t.Fatalf("failed to create ignore matcher: %v", err)
	}

	scanner := NewScanner(tmpDir, ignoreMatcher).
		WithCustomExtensions([]string{"  .TENGO  "})

	files, _, err := scanner.Scan()
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}

	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d: %+v", len(files), files)
	}
}

func TestScanner_WithCustomExtensions_RejectsInvalidEntries(t *testing.T) {
	tmpDir := t.TempDir()

	// Files exercising the various invalid-entry forms.
	if err := os.WriteFile(filepath.Join(tmpDir, "bad1"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(tmpDir, "bad2.foo"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	ignoreMatcher, err := NewIgnoreMatcher(tmpDir, []string{}, "")
	if err != nil {
		t.Fatal(err)
	}

	// All these inputs should be silently dropped: empty, missing dot, just whitespace.
	scanner := NewScanner(tmpDir, ignoreMatcher).
		WithCustomExtensions([]string{"", "foo", "   ", ".."})

	files, _, err := scanner.Scan()
	if err != nil {
		t.Fatal(err)
	}
	// ".." is a valid extension-with-dot, so .foo files might match if treated wrong.
	// But filepath.Ext("bad2.foo") == ".foo", which we did NOT add. Should be 0 files.
	if len(files) != 0 {
		t.Errorf("expected no files indexed from invalid extensions, got %+v", files)
	}
}

func TestScanner_CustomExtensions_BinaryStillSkipped(t *testing.T) {
	tmpDir := t.TempDir()

	// A "tengo" file that is actually binary (null bytes) — should be skipped
	// even with the extension whitelisted.
	binFile := filepath.Join(tmpDir, "blob.tengo")
	if err := os.WriteFile(binFile, []byte{0x00, 0x01, 0x02, 0x03}, 0644); err != nil {
		t.Fatal(err)
	}

	ignoreMatcher, err := NewIgnoreMatcher(tmpDir, []string{}, "")
	if err != nil {
		t.Fatal(err)
	}

	scanner := NewScanner(tmpDir, ignoreMatcher).
		WithCustomExtensions([]string{".tengo"})

	// Scan reads content + binary check; should drop the binary blob.
	files, _, err := scanner.Scan()
	if err != nil {
		t.Fatal(err)
	}

	if len(files) != 0 {
		t.Errorf("expected binary .tengo to be skipped, got %+v", files)
	}
}

func TestScanner_MaxFileSizeConfigurable(t *testing.T) {
	tmpDir := t.TempDir()
	// medium.go = 1.5 MB (over the default, under a 2 MB cap);
	// large.go = 2.5 MB (over both).
	if err := os.WriteFile(filepath.Join(tmpDir, "medium.go"), bytes.Repeat([]byte("a "), 768*1024), 0644); err != nil {
		t.Fatalf("write medium.go: %v", err)
	}

	if err := os.WriteFile(filepath.Join(tmpDir, "large.go"), bytes.Repeat([]byte("b "), 1280*1024), 0644); err != nil {
		t.Fatalf("write large.go: %v", err)
	}

	ignoreMatcher, err := NewIgnoreMatcher(tmpDir, []string{}, "")
	if err != nil {
		t.Fatalf("ignore matcher: %v", err)
	}

	filePaths := func(files []FileInfo) []string {
		paths := make([]string, len(files))
		for i, f := range files {
			paths[i] = f.Path
		}

		return paths
	}

	t.Run("default skips files over 1 MB", func(t *testing.T) {
		files, _, err := NewScanner(tmpDir, ignoreMatcher).Scan()
		if err != nil {
			t.Fatalf("Scan: %v", err)
		}

		if len(files) != 0 {
			t.Fatalf("expected no files with the default 1 MB limit, got %v", filePaths(files))
		}
	})

	t.Run("custom limit applies to Scan", func(t *testing.T) {
		files, skipped, err := NewScanner(tmpDir, ignoreMatcher).WithMaxFileSize(2 * 1024 * 1024).Scan()
		if err != nil {
			t.Fatalf("Scan: %v", err)
		}

		if !slices.Contains(filePaths(files), "medium.go") {
			t.Error("expected medium.go (1.5 MB) indexed under a 2 MB limit")
		}

		if slices.Contains(filePaths(files), "large.go") {
			t.Error("expected large.go (2.5 MB) skipped under a 2 MB limit")
		}

		if !slices.Contains(skipped, "large.go (too large)") {
			t.Error("expected large.go reported as too large")
		}
	})

	t.Run("custom limit applies to ScanFile", func(t *testing.T) {
		// Default limit: the watcher path skips the oversized file.
		fi, err := NewScanner(tmpDir, ignoreMatcher).ScanFile("medium.go")
		if err != nil {
			t.Fatalf("ScanFile: %v", err)
		}

		if fi != nil {
			t.Error("expected medium.go skipped by ScanFile with the default limit")
		}

		fi, err = NewScanner(tmpDir, ignoreMatcher).WithMaxFileSize(2 * 1024 * 1024).ScanFile("medium.go")
		if err != nil {
			t.Fatalf("ScanFile: %v", err)
		}

		if fi == nil {
			t.Fatal("expected medium.go returned by ScanFile under a 2 MB limit")
		}

		fi, err = NewScanner(tmpDir, ignoreMatcher).WithMaxFileSize(2 * 1024 * 1024).ScanFile("large.go")
		if err != nil {
			t.Fatalf("ScanFile: %v", err)
		}

		if fi != nil {
			t.Error("expected large.go skipped by ScanFile under a 2 MB limit")
		}
	})

	t.Run("custom limit applies to ScanMetadata", func(t *testing.T) {
		metas, _, err := NewScanner(tmpDir, ignoreMatcher).WithMaxFileSize(2 * 1024 * 1024).ScanMetadata()
		if err != nil {
			t.Fatalf("ScanMetadata: %v", err)
		}

		if len(metas) != 1 || metas[0].Path != "medium.go" {
			t.Fatalf("expected only medium.go in metadata, got %+v", metas)
		}
	})

	t.Run("non-positive limit keeps the default", func(t *testing.T) {
		files, _, err := NewScanner(tmpDir, ignoreMatcher).
			WithMaxFileSize(0).
			WithMaxFileSize(-1024).Scan()
		if err != nil {
			t.Fatalf("Scan: %v", err)
		}

		if len(files) != 0 {
			t.Fatalf("expected non-positive limits ignored (default 1 MB), got %v", filePaths(files))
		}
	})
}
