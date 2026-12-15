//go:build !windows

package tests

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAntigravityTitleScript(t *testing.T) {
	scriptPath := filepath.Join(repository(t), "home/.gemini/antigravity-cli/title.sh")
	info, err := os.Stat(scriptPath)
	if err != nil {
		t.Fatalf("stat %s: %v", scriptPath, err)
	}
	if info.Mode()&0o111 == 0 {
		t.Fatalf("%s must be executable (mode %v)", scriptPath, info.Mode())
	}

	tests := []struct {
		name  string
		stdin string
		env   []string
		want  string
	}{
		{
			name:  "formats project_dir and conversation_title",
			stdin: `{"conversation_title":"Fix login redirect","workspace":{"project_dir":"/tmp/work/project","current_dir":"/tmp/work/project/internal/auth"}}`,
			want:  "project: Fix login redirect",
		},
		{
			name:  "falls back to workspace.current_dir and normalizes whitespace",
			stdin: "{\"conversation_title\":\"  Fix\\tlogin\\nredirect\\u0007  \",\"workspace\":{\"current_dir\":\"/tmp/work/project\"}}",
			want:  "project: Fix login redirect",
		},
		{
			name:  "preserves utf8 japanese conversation title with project",
			stdin: `{"conversation_title":"タブ名の自動更新","workspace":{"project_dir":"/tmp/work/dotfiles"}}`,
			want:  "dotfiles: タブ名の自動更新",
		},
		{
			name:  "avoids duplicating project name when title matches",
			stdin: `{"conversation_title":"dotfiles","workspace":{"project_dir":"/tmp/work/dotfiles"}}`,
			want:  "dotfiles",
		},
		{
			name:  "outputs conversation title alone when project missing",
			stdin: `{"conversation_title":"Fix login redirect"}`,
			want:  "Fix login redirect",
		},
		{
			name:  "falls back to project_dir when title absent",
			stdin: `{"workspace":{"project_dir":"/tmp/work/sample-repo","current_dir":"/tmp/work/sample-repo/sub"}}`,
			want:  "sample-repo",
		},
		{
			name:  "falls back to current_dir when title null",
			stdin: `{"conversation_title":null,"workspace":{"current_dir":"/tmp/work/sample-repo"}}`,
			want:  "sample-repo",
		},
		{
			name:  "falls back to current_dir when title empty",
			stdin: `{"conversation_title":"","workspace":{"current_dir":"/tmp/work/sample-repo"}}`,
			want:  "sample-repo",
		},
		{
			name:  "falls back to current_dir when title whitespace only",
			stdin: "{\"conversation_title\":\"  \\t\\n  \",\"workspace\":{\"current_dir\":\"/tmp/work/sample-repo/\"}}",
			want:  "sample-repo",
		},
		{
			name:  "prefers workspace.project_dir over cwd",
			stdin: `{"cwd":"/tmp/work/from-cwd","workspace":{"project_dir":"/tmp/work/from-project"}}`,
			want:  "from-project",
		},
		{
			name:  "falls back to cwd when workspace missing",
			stdin: `{"cwd":"/tmp/work/from-cwd"}`,
			want:  "from-cwd",
		},
		{
			name:  "handles non-object workspace with title",
			stdin: `{"workspace":"invalid","cwd":"/tmp/work/from-cwd","conversation_title":"Fix issue"}`,
			want:  "from-cwd: Fix issue",
		},
		{
			name:  "handles non-object workspace without title",
			stdin: `{"workspace":"invalid","cwd":"/tmp/work/from-cwd"}`,
			want:  "from-cwd",
		},
		{
			name:  "preserves root directory without title",
			stdin: `{"workspace":{"current_dir":"/"}}`,
			want:  "/",
		},
		{
			name:  "formats root directory with title",
			stdin: `{"conversation_title":"Inspect","workspace":{"current_dir":"/"}}`,
			want:  "/: Inspect",
		},
		{
			name:  "empty stdin falls back to Antigravity",
			stdin: "",
			want:  "Antigravity",
		},
		{
			name:  "malformed json falls back to Antigravity",
			stdin: "{not-json",
			want:  "Antigravity",
		},
		{
			name:  "unavailable jq falls back to Antigravity",
			stdin: `{"conversation_title":"Fix login redirect"}`,
			env:   []string{"JQ_BIN=/nonexistent/jq"},
			want:  "Antigravity",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command("/bin/sh", scriptPath)
			cmd.Stdin = strings.NewReader(tc.stdin)
			cmd.Env = append(os.Environ(), tc.env...)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			if err := cmd.Run(); err != nil {
				t.Fatalf("title.sh exited with error: %v (stderr: %s)", err, stderr.String())
			}

			out := stdout.String()
			trimmed := strings.TrimSuffix(out, "\n")
			if strings.Contains(trimmed, "\n") || strings.Contains(trimmed, "\r") {
				t.Fatalf("output must be a single line, got %q", out)
			}
			if trimmed != tc.want {
				t.Fatalf("output = %q, want %q", trimmed, tc.want)
			}
		})
	}
}
