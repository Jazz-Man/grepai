package mcp

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/yoanbernabeu/grepai/config"
)

// writeInvalidConfig puts a config with one invalid option into projectRoot.
func writeInvalidConfig(t *testing.T, projectRoot string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Join(projectRoot, config.ConfigDir), 0o755); err != nil {
		t.Fatalf("mkdir config dir: %v", err)
	}

	invalid := "embedder:\n  provider: ollamaa\n"
	if err := os.WriteFile(config.GetConfigPath(projectRoot), []byte(invalid), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
}

// TestTools_reject_invalid_project_config verifies that every tool of a single
// project answers with the config problem instead of a result built without the
// settings the file was meant to provide. search, index_status and the rpg
// tools load the config themselves; the tools below did not.
func TestTools_reject_invalid_project_config(t *testing.T) {
	ctx := context.Background()
	projectRoot := seedRefsTestStore(t)
	writeInvalidConfig(t, projectRoot)
	s := &Server{projectRoot: projectRoot}

	want := `embedder.provider must be one of: ollama, lmstudio, openai, synthetic, openrouter, requesty; got "ollamaa"`
	calls := []struct {
		tool string
		call func() (*mcp.CallToolResult, error)
	}{
		{"grepai_trace_callers", func() (*mcp.CallToolResult, error) {
			return s.handleTraceCallers(ctx, refsTestRequest(map[string]any{"symbol": "uidConsumer", "format": "json"}))
		}},
		{"grepai_trace_callees", func() (*mcp.CallToolResult, error) {
			return s.handleTraceCallees(ctx, refsTestRequest(map[string]any{"symbol": "uidConsumer", "format": "json"}))
		}},
		{"grepai_trace_graph", func() (*mcp.CallToolResult, error) {
			return s.handleTraceGraph(ctx, refsTestRequest(map[string]any{"symbol": "uidConsumer", "format": "json"}))
		}},
		{"grepai_refs_readers", func() (*mcp.CallToolResult, error) {
			return s.handleRefsReaders(ctx, refsTestRequest(map[string]any{"symbol": "uid", "format": "json"}))
		}},
		{"grepai_refs_writers", func() (*mcp.CallToolResult, error) {
			return s.handleRefsWriters(ctx, refsTestRequest(map[string]any{"symbol": "uid", "format": "json"}))
		}},
		{"grepai_refs_graph", func() (*mcp.CallToolResult, error) {
			return s.handleRefsGraph(ctx, refsTestRequest(map[string]any{"symbol": "uid", "format": "json"}))
		}},
		{"grepai_stats", func() (*mcp.CallToolResult, error) {
			return s.handleStats(ctx, refsTestRequest(nil))
		}},
	}

	for _, tc := range calls {
		t.Run(tc.tool, func(t *testing.T) {
			result, err := tc.call()
			if err != nil {
				t.Fatalf("%s returned error: %v", tc.tool, err)
			}

			if !result.IsError {
				t.Fatalf("%s answered with a result although the project config is invalid: %q", tc.tool, textResultPayload(t, result))
			}

			if got := textResultPayload(t, result); !strings.Contains(got, want) {
				t.Fatalf("%s error = %q, want it to contain %q", tc.tool, got, want)
			}
		})
	}
}

// TestHandleTraceCallers_without_config_file_still_answers pins the boundary of
// the check above: a project that has no config file is not an invalid one.
// Tools that read only the symbol index keep working without it.
func TestHandleTraceCallers_without_config_file_still_answers(t *testing.T) {
	projectRoot := seedRefsTestStore(t)
	s := &Server{projectRoot: projectRoot}

	result, err := s.handleTraceCallers(context.Background(), refsTestRequest(map[string]any{
		"symbol": "uidConsumer",
		"format": "json",
	}))
	if err != nil {
		t.Fatalf("handleTraceCallers returned error: %v", err)
	}

	if result.IsError {
		t.Fatalf("handleTraceCallers error = %q, want the symbol index to be used without a config file", textResultPayload(t, result))
	}
}
