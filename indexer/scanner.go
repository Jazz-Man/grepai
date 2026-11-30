package indexer

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"unicode/utf8"
)

const (
	defaultMaxFileSize = 1 * 1024 * 1024 // 1 MB
)

// MinifiedPatterns lists patterns for minified files to skip by default.
var MinifiedPatterns = []string{
	".min.js",
	".min.css",
	".bundle.js",
	".bundle.css",
}

// isMinifiedFile checks if a file is a minified file based on naming patterns.
func isMinifiedFile(path string) bool {
	lowerPath := strings.ToLower(path)
	for _, pattern := range MinifiedPatterns {
		if strings.HasSuffix(lowerPath, pattern) {
			return true
		}
	}

	return false
}

// SupportedExtensions lists file extensions to index.
var SupportedExtensions = map[string]bool{
	".go":     true,
	".gd":     true,
	".js":     true,
	".ts":     true,
	".jsx":    true,
	".tsx":    true,
	".py":     true,
	".rb":     true,
	".java":   true,
	".c":      true,
	".cpp":    true,
	".cc":     true,
	".cxx":    true,
	".h":      true,
	".hpp":    true,
	".hxx":    true,
	".cs":     true,
	".php":    true,
	".rs":     true,
	".swift":  true,
	".kt":     true,
	".scala":  true,
	".vue":    true,
	".svelte": true,
	".html":   true,
	".css":    true,
	".scss":   true,
	".less":   true,
	".sql":    true,
	".sh":     true,
	".bash":   true,
	".zsh":    true,
	".yaml":   true,
	".yml":    true,
	".json":   true,
	".xml":    true,
	".md":     true,
	".txt":    true,
	".toml":   true,
	".ini":    true,
	".cfg":    true,
	".conf":   true,
	".env":    true,
	".lua":    true,
	".r":      true,
	".R":      true,
	".dart":   true,
	".ex":     true,
	".exs":    true,
	".erl":    true,
	".clj":    true,
	".hs":     true,
	".ml":     true,
	".fs":     true,
	".elm":    true,
	".nim":    true,
	".zig":    true,
	".proto":  true,
	".tf":     true,
	".hcl":    true,
	".pas":    true, // Pascal source file
	".dpr":    true, // Delphi project file
}

type FileInfo struct {
	Path    string
	Size    int64
	ModTime int64
	Hash    string
	Content string
}

type FileMeta struct {
	Path    string
	Size    int64
	ModTime int64
}

type Scanner struct {
	root         string
	ignore       *IgnoreMatcher
	extraExts    map[string]bool
	maxFileSize  int64
	scanFileCall atomic.Int64
}

func NewScanner(root string, ignore *IgnoreMatcher) *Scanner {
	return &Scanner{
		root:        root,
		ignore:      ignore,
		maxFileSize: defaultMaxFileSize,
	}
}

// WithCustomExtensions returns the scanner with the given extensions added to
// the set of extensions it will index, on top of SupportedExtensions. Entries
// must include the leading dot ("." e.g., ".tengo"); they are normalized to
// lowercase and entries missing the dot or empty are silently dropped.
func (s *Scanner) WithCustomExtensions(exts []string) *Scanner {
	for _, raw := range exts {
		ext := strings.ToLower(strings.TrimSpace(raw))
		if ext == "" || !strings.HasPrefix(ext, ".") {
			continue
		}

		if s.extraExts == nil {
			s.extraExts = make(map[string]bool)
		}

		s.extraExts[ext] = true
	}

	return s
}

// WithMaxFileSize returns the scanner with the given cap on the size of
// files it will index. Values <= 0 are ignored, keeping the built-in
// default of 1 MB.
func (s *Scanner) WithMaxFileSize(size int64) *Scanner {
	if size > 0 {
		s.maxFileSize = size
	}

	return s
}

// IsSupported reports whether files with the given lowercase extension are
// indexed: built-in SupportedExtensions plus custom extensions.
func (s *Scanner) IsSupported(ext string) bool {
	if SupportedExtensions[ext] {
		return true
	}

	return s.extraExts[ext]
}

// ScanMetadata scans indexable files and returns only file metadata.
// It avoids reading file contents and hash computation for a faster first pass.
func (s *Scanner) ScanMetadata() ([]FileMeta, []string, error) {
	var (
		files   []FileMeta
		skipped []string
	)

	err := filepath.WalkDir(s.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // Skip files we can't access
		}

		relPath, err := filepath.Rel(s.root, path)
		if err != nil {
			return nil
		}
		// Store/compare paths with forward slashes so Windows scans match
		// Postgres / workspace ListDocuments keys (see IndexAll orphan delete).
		relPath = filepath.ToSlash(relPath)

		// Handle directories: use ShouldSkipDir to respect .grepaiignore negations
		if d.IsDir() {
			if s.ignore.ShouldSkipDir(relPath) {
				return filepath.SkipDir
			}

			return nil // Descend into the directory
		}

		// Skip ignored files
		if s.ignore.ShouldIgnore(relPath) {
			return nil
		}

		// Check extension
		ext := strings.ToLower(filepath.Ext(path))
		if !s.IsSupported(ext) {
			return nil
		}

		// Skip minified files
		if isMinifiedFile(relPath) {
			skipped = append(skipped, relPath+" (minified)")

			return nil
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}

		// Skip large files
		if info.Size() > s.maxFileSize {
			skipped = append(skipped, relPath+" (too large)")

			return nil
		}

		files = append(files, FileMeta{
			Path:    relPath,
			Size:    info.Size(),
			ModTime: info.ModTime().Unix(),
		})

		return nil
	})

	return files, skipped, err
}

func (s *Scanner) Scan() ([]FileInfo, []string, error) {
	var (
		files   []FileInfo
		skipped []string
	)

	// Files are read through the root, not by their path: a symbolic link
	// planted in the project cannot lead to a file outside it. Only links with
	// a relative target inside the project are followed.
	root, err := os.OpenRoot(s.root)
	if err != nil {
		// The walk skips a root it cannot read and finds no file either.
		return nil, nil, nil
	}
	defer root.Close()

	err = filepath.WalkDir(s.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // Skip files we can't access
		}

		relPath, err := filepath.Rel(s.root, path)
		if err != nil {
			return nil
		}

		relPath = filepath.ToSlash(relPath)

		// Handle directories: use ShouldSkipDir to respect .grepaiignore negations
		if d.IsDir() {
			if s.ignore.ShouldSkipDir(relPath) {
				return filepath.SkipDir
			}

			return nil // Descend into the directory
		}

		// Skip ignored files
		if s.ignore.ShouldIgnore(relPath) {
			return nil
		}

		// Check extension
		ext := strings.ToLower(filepath.Ext(path))
		if !s.IsSupported(ext) {
			return nil
		}

		// Skip minified files
		if isMinifiedFile(relPath) {
			skipped = append(skipped, relPath+" (minified)")

			return nil
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}

		// Skip large files
		if info.Size() > s.maxFileSize {
			skipped = append(skipped, relPath+" (too large)")

			return nil
		}

		// Read file content
		content, err := root.ReadFile(filepath.FromSlash(relPath))
		if err != nil {
			if d.Type()&fs.ModeSymlink != 0 {
				skipped = append(skipped, relPath+" (symbolic link not followed)")
			}

			return nil
		}

		// Skip binary files
		if !utf8.Valid(content) || containsNull(content) {
			return nil
		}

		// Calculate hash
		hash := sha256.Sum256(content)

		files = append(files, FileInfo{
			Path:    relPath,
			Size:    info.Size(),
			ModTime: info.ModTime().Unix(),
			Hash:    hex.EncodeToString(hash[:]),
			Content: string(content),
		})

		return nil
	})

	return files, skipped, err
}

// ScanFileCallCount returns how many times ScanFile has been called on this
// scanner. Used by tests to assert startup paths do not re-read unchanged files.
func (s *Scanner) ScanFileCallCount() int64 {
	return s.scanFileCall.Load()
}

func (s *Scanner) ScanFile(relPath string) (*FileInfo, error) {
	s.scanFileCall.Add(1)

	relPath = filepath.ToSlash(relPath)

	// Skip minified files
	if isMinifiedFile(relPath) {
		return nil, nil
	}

	// Read through the root for the same reason as Scan does.
	root, err := os.OpenRoot(s.root)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	info, err := root.Stat(filepath.FromSlash(relPath))
	if err != nil {
		return nil, err
	}

	if info.Size() > s.maxFileSize {
		return nil, nil // Skip large files
	}

	content, err := root.ReadFile(filepath.FromSlash(relPath))
	if err != nil {
		return nil, err
	}

	if !utf8.Valid(content) || containsNull(content) {
		return nil, nil // Skip binary files
	}

	hash := sha256.Sum256(content)

	return &FileInfo{
		Path:    relPath,
		Size:    info.Size(),
		ModTime: info.ModTime().Unix(),
		Hash:    hex.EncodeToString(hash[:]),
		Content: string(content),
	}, nil
}

func containsNull(data []byte) bool {
	return slices.Contains(data, 0)
}

func HashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}
