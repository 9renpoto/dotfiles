package tests

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAntigravityTitleWindowsScript(t *testing.T) {
	scriptPath := filepath.Join(repository(t), "home/.gemini/antigravity-cli/title.ps1")
	if _, err := os.Stat(scriptPath); err != nil {
		t.Fatalf("stat %s: %v", scriptPath, err)
	}

	shell, err := exec.LookPath("pwsh")
	if err != nil {
		shell, err = exec.LookPath("powershell.exe")
	}
	if err != nil {
		if runtime.GOOS == "windows" {
			t.Fatalf("PowerShell not found on Windows: %v", err)
		}
		t.Skip("pwsh/powershell.exe not installed")
	}

	tests := []struct {
		name  string
		stdin string
		want  string
	}{
		{
			name:  "formats project_dir and conversation_title",
			stdin: `{"conversation_title":"Fix login redirect","workspace":{"project_dir":"C:\\work\\project","current_dir":"C:\\work\\project\\internal\\auth"}}`,
			want:  "project: Fix login redirect",
		},
		{
			name:  "falls back to workspace.current_dir and normalizes whitespace",
			stdin: "{\"conversation_title\":\"  Fix\\tlogin\\nredirect\\u0007  \",\"workspace\":{\"current_dir\":\"C:\\\\work\\\\project\"}}",
			want:  "project: Fix login redirect",
		},
		{
			name:  "preserves utf8 japanese conversation title with project",
			stdin: `{"conversation_title":"タブ名の自動更新","workspace":{"project_dir":"C:\\work\\dotfiles"}}`,
			want:  "dotfiles: タブ名の自動更新",
		},
		{
			name:  "avoids duplicating project name when title matches",
			stdin: `{"conversation_title":"dotfiles","workspace":{"project_dir":"C:\\work\\dotfiles"}}`,
			want:  "dotfiles",
		},
		{
			name:  "outputs conversation title alone when project missing",
			stdin: `{"conversation_title":"Fix login redirect"}`,
			want:  "Fix login redirect",
		},
		{
			name:  "falls back to project_dir when title absent",
			stdin: `{"workspace":{"project_dir":"C:\\work\\sample-repo","current_dir":"C:\\work\\sample-repo\\sub"}}`,
			want:  "sample-repo",
		},
		{
			name:  "falls back to current_dir when title null",
			stdin: `{"conversation_title":null,"workspace":{"current_dir":"C:\\work\\sample-repo"}}`,
			want:  "sample-repo",
		},
		{
			name:  "falls back to current_dir when title empty",
			stdin: `{"conversation_title":"","workspace":{"current_dir":"C:\\work\\sample-repo"}}`,
			want:  "sample-repo",
		},
		{
			name:  "falls back to current_dir when title whitespace only",
			stdin: "{\"conversation_title\":\"  \\t\\n  \",\"workspace\":{\"current_dir\":\"C:\\\\work\\\\sample-repo\\\\\"}}",
			want:  "sample-repo",
		},
		{
			name:  "prefers workspace.project_dir over cwd",
			stdin: `{"cwd":"C:\\work\\from-cwd","workspace":{"project_dir":"C:\\work\\from-project"}}`,
			want:  "from-project",
		},
		{
			name:  "falls back to cwd when workspace missing",
			stdin: `{"cwd":"C:\\work\\from-cwd"}`,
			want:  "from-cwd",
		},
		{
			name:  "handles non-object workspace with title",
			stdin: `{"workspace":"invalid","cwd":"C:\\work\\from-cwd","conversation_title":"Fix issue"}`,
			want:  "from-cwd: Fix issue",
		},
		{
			name:  "handles non-object workspace without title",
			stdin: `{"workspace":"invalid","cwd":"C:\\work\\from-cwd"}`,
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
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(shell, "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", scriptPath)
			cmd.Stdin = strings.NewReader(tc.stdin)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			if err := cmd.Run(); err != nil {
				t.Fatalf("title.ps1 exited with error: %v (stderr: %s)", err, stderr.String())
			}

			out := strings.ReplaceAll(stdout.String(), "\r\n", "\n")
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
