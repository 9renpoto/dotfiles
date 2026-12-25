package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	dotrex "github.com/9renpoto/dotfiles/internal/rex"
)

func TestRefreshWindowsPathPreservesUnicode(t *testing.T) {
	for _, native := range []bool{false, true} {
		name := "UTF-8 output contract"
		if native {
			name = "Windows PowerShell legacy code page"
		}
		t.Run(name, func(t *testing.T) {
			if native && runtime.GOOS != "windows" {
				t.Skip("requires Windows PowerShell")
			}
			powershell := ""
			if native {
				var err error
				powershell, err = exec.LookPath("powershell.exe")
				if err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("PATH", "")
			err := refreshWindowsPath(context.Background(), func(ctx context.Context, command string, args ...string) ([]byte, error) {
				if command != "powershell.exe" || len(args) != 3 {
					t.Fatalf("unexpected command: %s %q", command, args)
				}
				script := args[2]
				if !native {
					encoding := strings.Index(script, "[Console]::OutputEncoding")
					if encoding < 0 || encoding > strings.Index(script, "ConvertTo-Json") {
						t.Fatal("PowerShell output encoding must be set before JSON serialization")
					}
					return []byte(`{"Machine":"C:\\表","User":"D:\\利用者"}`), nil
				}
				script = strings.ReplaceAll(script, "[Environment]::GetEnvironmentVariable('Path','Machine')", "('C:\\'+[char]0x8868)")
				script = strings.ReplaceAll(script, "[Environment]::GetEnvironmentVariable('Path','User')", "('D:\\'+[char]0x5229+[char]0x7528+[char]0x8005)")
				script = "[Console]::OutputEncoding=[Text.Encoding]::GetEncoding(932); " + script
				return exec.CommandContext(ctx, powershell, "-NoProfile", "-Command", script).CombinedOutput()
			})
			if err != nil {
				t.Fatal(err)
			}
			want := strings.Join([]string{`C:\表`, `D:\利用者`}, string(os.PathListSeparator))
			if got := os.Getenv("PATH"); got != want {
				t.Fatalf("PATH = %q, want %q", got, want)
			}
		})
	}
}

func TestRunPackages(t *testing.T) {
	root := t.TempDir()
	manifest := "Brewfile"
	commandName := "brew"
	wantArgs := []string{"bundle", "--file=" + filepath.Join(root, manifest)}
	if runtime.GOOS == "windows" {
		manifest = "winget-packages.json"
		commandName = "winget.exe"
		wantArgs = []string{"import", "--import-file", filepath.Join(root, manifest), "--ignore-unavailable", "--ignore-versions", "--accept-package-agreements", "--accept-source-agreements"}
	}
	if err := os.WriteFile(filepath.Join(root, manifest), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var gotName string
	var gotArgs []string
	var stdout, stderr bytes.Buffer
	wantErr := errors.New("installer failed")
	err := run(context.Background(), []string{"packages"}, root, &stdout, &stderr,
		func(_ context.Context, name string, args ...string) error {
			gotName, gotArgs = name, args
			return wantErr
		})
	if !errors.Is(err, wantErr) {
		t.Fatalf("run() error = %v, want %v", err, wantErr)
	}
	if gotName != commandName || !reflect.DeepEqual(gotArgs, wantArgs) {
		t.Fatalf("command = %q %q", gotName, gotArgs)
	}
	if runtime.GOOS == "windows" && (stdout.Len() != 0 || stderr.Len() != 0) {
		t.Fatalf("stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
	if runtime.GOOS != "windows" && (stdout.String() != "Installing Homebrew packages from Brewfile.\n" || stderr.Len() == 0) {
		t.Fatalf("stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
}

func TestRunPackagesRejectsMissingManifest(t *testing.T) {
	err := run(context.Background(), []string{"packages"}, t.TempDir(), &bytes.Buffer{}, &bytes.Buffer{},
		func(context.Context, string, ...string) error { t.Fatal("unexpected command"); return nil })
	if err == nil {
		t.Fatal("expected missing manifest error")
	}
}

func TestRunRejectsUnknownCommand(t *testing.T) {
	err := run(context.Background(), []string{"unknown"}, t.TempDir(), &bytes.Buffer{}, &bytes.Buffer{},
		func(context.Context, string, ...string) error { t.Fatal("unexpected command"); return nil })
	if err == nil {
		t.Fatal("expected unknown command error")
	}
}

func TestGitCredentialsSkipsWhenGitHubCLIIsMissing(t *testing.T) {
	var stdout bytes.Buffer
	err := gitCredentials(context.Background(), &stdout,
		func(context.Context, string, ...string) error { t.Fatal("unexpected command"); return nil },
		func(string) (string, error) { return "", errors.New("not found") })
	if err != nil || stdout.String() != "gh not found; skipping 'gh auth setup-git'.\n" {
		t.Fatalf("gitCredentials() = %v, output %q", err, stdout.String())
	}
}

func TestGitCredentialsSkipsWhenUnauthenticated(t *testing.T) {
	var stdout bytes.Buffer
	var calls [][]string
	err := gitCredentials(context.Background(), &stdout,
		func(_ context.Context, name string, args ...string) error {
			calls = append(calls, append([]string{name}, args...))
			return errors.New("not authenticated")
		}, func(string) (string, error) { return "/usr/bin/gh", nil })
	if err != nil || !reflect.DeepEqual(calls, [][]string{{"gh", "auth", "status"}}) {
		t.Fatalf("gitCredentials() = %v, calls %q", err, calls)
	}
	if !strings.Contains(stdout.String(), "gh is not authenticated") {
		t.Fatalf("output = %q", stdout.String())
	}
}

func TestGitCredentialsConfiguresAuthenticatedGitHubCLI(t *testing.T) {
	var stdout bytes.Buffer
	var calls [][]string
	err := gitCredentials(context.Background(), &stdout,
		func(_ context.Context, name string, args ...string) error {
			calls = append(calls, append([]string{name}, args...))
			return nil
		}, func(string) (string, error) { return "/usr/bin/gh", nil })
	want := [][]string{{"gh", "auth", "status"}, {"gh", "auth", "setup-git"}}
	if err != nil || !reflect.DeepEqual(calls, want) {
		t.Fatalf("gitCredentials() = %v, calls %q", err, calls)
	}
}

func TestParseRexServerArgs(t *testing.T) {
	t.Run("parses defaults", func(t *testing.T) {
		opts, err := parseRexServerArgs(nil)
		if err != nil {
			t.Fatalf("parseRexServerArgs() error = %v", err)
		}
		if opts.User || len(opts.ExtraArgs) != 0 {
			t.Fatalf("unexpected opts: %+v", opts)
		}
	})

	t.Run("parses user and passthrough args", func(t *testing.T) {
		opts, err := parseRexServerArgs([]string{"--user", "--", "--tailscale", "--unknown-to-wrapper"})
		if err != nil {
			t.Fatalf("parseRexServerArgs() error = %v", err)
		}
		if !opts.User || !reflect.DeepEqual(opts.ExtraArgs, []string{"--tailscale", "--unknown-to-wrapper"}) {
			t.Fatalf("unexpected opts: %+v", opts)
		}
	})

	t.Run("rejects unknown flag before separator", func(t *testing.T) {
		if _, err := parseRexServerArgs([]string{"--bogus"}); err == nil {
			t.Fatal("expected error for unknown flag")
		}
	})
}

func TestRunRexServerRejectsUnknownFlag(t *testing.T) {
	err := run(context.Background(), []string{"rex-server", "--bogus"}, t.TempDir(), &bytes.Buffer{}, &bytes.Buffer{},
		func(context.Context, string, ...string) error { t.Fatal("unexpected command"); return nil })
	if err == nil {
		t.Fatal("expected error for unknown rex-server flag")
	}
}

func TestInteractiveRunnerHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_INTERACTIVE_HELPER") != "1" {
		return
	}
	_, _ = io.WriteString(os.Stderr, "prompt:")
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		os.Exit(2)
	}
	_, _ = io.WriteString(os.Stdout, "stdin="+string(data))
	if os.Getenv("GO_INTERACTIVE_HELPER_FAIL") == "1" {
		os.Exit(1)
	}
	os.Exit(0)
}

func TestInteractiveRunner(t *testing.T) {
	t.Run("streams stdin, stdout, and stderr interactively", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		runner := interactiveRunner(strings.NewReader("secret\n"), &stdout, &stderr)
		t.Setenv("GO_WANT_INTERACTIVE_HELPER", "1")
		out, err := runner(context.Background(), os.Args[0], "-test.run=^TestInteractiveRunnerHelperProcess$")
		if err != nil {
			t.Fatalf("interactiveRunner() error = %v, stderr = %q", err, stderr.String())
		}
		if len(out) != 0 {
			t.Fatalf("interactiveRunner() returned captured output %q, want empty", out)
		}
		if !strings.Contains(stderr.String(), "prompt:") {
			t.Fatalf("stderr = %q, want prompt:", stderr.String())
		}
		if !strings.Contains(stdout.String(), "stdin=secret\n") {
			t.Fatalf("stdout = %q, want stdin=secret\\n", stdout.String())
		}
	})

	t.Run("propagates command failure", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		runner := interactiveRunner(strings.NewReader(""), &stdout, &stderr)
		t.Setenv("GO_WANT_INTERACTIVE_HELPER", "1")
		t.Setenv("GO_INTERACTIVE_HELPER_FAIL", "1")
		if _, err := runner(context.Background(), os.Args[0], "-test.run=^TestInteractiveRunnerHelperProcess$"); err == nil {
			t.Fatal("expected error from failing interactive command")
		}
		if !strings.Contains(stderr.String(), "prompt:") {
			t.Fatalf("stderr = %q, want prompt:", stderr.String())
		}
	})
}

func TestParseRexKeepAwakeArgs(t *testing.T) {
	t.Run("parses defaults", func(t *testing.T) {
		opts, err := parseRexKeepAwakeArgs(nil)
		if err != nil {
			t.Fatalf("parseRexKeepAwakeArgs() error = %v", err)
		}
		if opts.Status || opts.Uninstall {
			t.Fatalf("unexpected opts: %+v", opts)
		}
	})

	t.Run("parses status", func(t *testing.T) {
		opts, err := parseRexKeepAwakeArgs([]string{"--status"})
		if err != nil {
			t.Fatalf("parseRexKeepAwakeArgs() error = %v", err)
		}
		if !opts.Status || opts.Uninstall {
			t.Fatalf("unexpected opts: %+v", opts)
		}
	})

	t.Run("parses uninstall", func(t *testing.T) {
		opts, err := parseRexKeepAwakeArgs([]string{"--uninstall"})
		if err != nil {
			t.Fatalf("parseRexKeepAwakeArgs() error = %v", err)
		}
		if opts.Status || !opts.Uninstall {
			t.Fatalf("unexpected opts: %+v", opts)
		}
	})

	t.Run("rejects unknown flag", func(t *testing.T) {
		if _, err := parseRexKeepAwakeArgs([]string{"--bogus"}); err == nil {
			t.Fatal("expected error for unknown flag")
		}
	})

	t.Run("rejects combining status and uninstall", func(t *testing.T) {
		if _, err := parseRexKeepAwakeArgs([]string{"--status", "--uninstall"}); err == nil {
			t.Fatal("expected error when combining --status and --uninstall")
		}
	})
}

func TestRunRexKeepAwakeRejectsUnknownFlag(t *testing.T) {
	err := run(context.Background(), []string{"rex-keepawake", "--bogus"}, t.TempDir(), &bytes.Buffer{}, &bytes.Buffer{},
		func(context.Context, string, ...string) error { t.Fatal("unexpected command"); return nil })
	if err == nil {
		t.Fatal("expected error for unknown rex-keepawake flag")
	}
}

func TestIntegrateRunsKeepAwakeSetupAfterSkills(t *testing.T) {
	var order []string
	var stdout bytes.Buffer
	err := integrate(
		context.Background(),
		t.TempDir(),
		&stdout,
		func(_ context.Context, name string, args ...string) error {
			order = append(order, "command:"+name+" "+strings.Join(args, " "))
			return nil
		},
		func(string) (string, error) {
			return "/usr/bin/gh", nil
		},
		func(context.Context, string, io.Writer) error {
			order = append(order, "sync-skills")
			return nil
		},
		func(_ context.Context, options dotrex.KeepAwakeOptions, _ io.Writer) error {
			order = append(order, fmt.Sprintf("rex-keepawake:respect=%v,status=%v,uninstall=%v", options.RespectOptOut, options.Status, options.Uninstall))
			return nil
		},
	)
	if err != nil {
		t.Fatalf("integrate() error = %v", err)
	}
	want := []string{
		"command:gh auth status",
		"command:gh auth setup-git",
		"sync-skills",
		"rex-keepawake:respect=true,status=false,uninstall=false",
	}
	if !reflect.DeepEqual(order, want) {
		t.Fatalf("order = %q, want %q", order, want)
	}
}

func TestWindowsIntegrateRunsProfilesGitConfigAndSkills(t *testing.T) {
	t.Run("runs steps in order", func(t *testing.T) {
		root := t.TempDir()
		documents := filepath.Join(t.TempDir(), "Documents")
		var order []string
		var stdout bytes.Buffer
		err := windowsIntegrate(
			context.Background(),
			root,
			documents,
			&stdout,
			func(gotDocs string, _ io.Writer) error {
				if gotDocs != documents {
					t.Fatalf("documents = %q, want %q", gotDocs, documents)
				}
				order = append(order, "install-profiles")
				return nil
			},
			func(_ context.Context, name string, args ...string) error {
				order = append(order, "command:"+name+" "+strings.Join(args, " "))
				return nil
			},
			func(_ context.Context, gotRoot string, _ io.Writer) error {
				if gotRoot != root {
					t.Fatalf("root = %q, want %q", gotRoot, root)
				}
				order = append(order, "sync-skills")
				return nil
			},
		)
		if err != nil {
			t.Fatalf("windowsIntegrate() error = %v", err)
		}
		want := []string{
			"install-profiles",
			"command:git config --global --replace-all include.path ~/.config/git/config",
			"sync-skills",
		}
		if !reflect.DeepEqual(order, want) {
			t.Fatalf("order = %q, want %q", order, want)
		}
	})

	t.Run("returns error from installProfiles without calling git or sync", func(t *testing.T) {
		wantErr := errors.New("profile failed")
		err := windowsIntegrate(
			context.Background(),
			t.TempDir(),
			filepath.Join(t.TempDir(), "Documents"),
			&bytes.Buffer{},
			func(string, io.Writer) error { return wantErr },
			func(context.Context, string, ...string) error {
				t.Fatal("unexpected git command")
				return nil
			},
			func(context.Context, string, io.Writer) error {
				t.Fatal("unexpected sync call")
				return nil
			},
		)
		if !errors.Is(err, wantErr) {
			t.Fatalf("windowsIntegrate() error = %v, want %v", err, wantErr)
		}
	})

	t.Run("returns error from git config without calling sync", func(t *testing.T) {
		wantErr := errors.New("git config failed")
		err := windowsIntegrate(
			context.Background(),
			t.TempDir(),
			filepath.Join(t.TempDir(), "Documents"),
			&bytes.Buffer{},
			func(string, io.Writer) error { return nil },
			func(context.Context, string, ...string) error { return wantErr },
			func(context.Context, string, io.Writer) error {
				t.Fatal("unexpected sync call")
				return nil
			},
		)
		if !errors.Is(err, wantErr) {
			t.Fatalf("windowsIntegrate() error = %v, want %v", err, wantErr)
		}
	})

	t.Run("returns error from sync", func(t *testing.T) {
		wantErr := errors.New("sync failed")
		err := windowsIntegrate(
			context.Background(),
			t.TempDir(),
			filepath.Join(t.TempDir(), "Documents"),
			&bytes.Buffer{},
			func(string, io.Writer) error { return nil },
			func(context.Context, string, ...string) error { return nil },
			func(context.Context, string, io.Writer) error { return wantErr },
		)
		if !errors.Is(err, wantErr) {
			t.Fatalf("windowsIntegrate() error = %v, want %v", err, wantErr)
		}
	})
}

func TestRunWindowsIntegrateInvokesSkillSync(t *testing.T) {
	t.Run("syncs skills while preserving custom PowerShell profile and configuring git", func(t *testing.T) {
		root := t.TempDir()
		home := t.TempDir()
		documents := filepath.Join(home, "Documents")
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)
		t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
		t.Setenv("PATH", t.TempDir())

		if err := os.WriteFile(filepath.Join(root, "Skillsfile"), []byte("github/repo skill\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		customProfile := filepath.Join(documents, "PowerShell", "profile.ps1")
		if err := os.MkdirAll(filepath.Dir(customProfile), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(customProfile, []byte("# custom profile"), 0o600); err != nil {
			t.Fatal(err)
		}

		var calls [][]string
		var stdout, stderr bytes.Buffer
		err := run(
			context.Background(),
			[]string{"windows-integrate", "--documents", documents},
			root,
			&stdout,
			&stderr,
			func(_ context.Context, name string, args ...string) error {
				calls = append(calls, append([]string{name}, args...))
				return nil
			},
		)
		if err != nil {
			t.Fatalf("run() error = %v", err)
		}
		wantCalls := [][]string{{"git", "config", "--global", "--replace-all", "include.path", "~/.config/git/config"}}
		if !reflect.DeepEqual(calls, wantCalls) {
			t.Fatalf("calls = %q, want %q", calls, wantCalls)
		}
		gotCustom, err := os.ReadFile(customProfile)
		if err != nil {
			t.Fatal(err)
		}
		if string(gotCustom) != "# custom profile" {
			t.Fatalf("custom PowerShell profile changed: %q", gotCustom)
		}
		winPSProfile := filepath.Join(documents, "WindowsPowerShell", "profile.ps1")
		gotWinPS, err := os.ReadFile(winPSProfile)
		if err != nil {
			t.Fatal(err)
		}
		wantShared := filepath.Join(home, ".config", "powershell", "profile.ps1")
		if !strings.Contains(string(gotWinPS), wantShared) {
			t.Fatalf("WindowsPowerShell profile = %q, want loader referencing %q", gotWinPS, wantShared)
		}
		if !strings.Contains(stdout.String(), "'gh skill' is unavailable; skipping skill sync.") {
			t.Fatalf("stdout = %q, want skill sync unavailable message", stdout.String())
		}
	})

	t.Run("returns error when Skillsfile is missing", func(t *testing.T) {
		root := t.TempDir()
		home := t.TempDir()
		documents := filepath.Join(home, "Documents")
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)
		t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
		t.Setenv("PATH", t.TempDir())

		var calls [][]string
		err := run(
			context.Background(),
			[]string{"windows-integrate", "--documents", documents},
			root,
			&bytes.Buffer{},
			&bytes.Buffer{},
			func(_ context.Context, name string, args ...string) error {
				calls = append(calls, append([]string{name}, args...))
				return nil
			},
		)
		if err == nil {
			t.Fatal("expected error when Skillsfile is missing")
		}
		if len(calls) != 1 {
			t.Fatalf("expected git config to run before missing Skillsfile error, calls = %q", calls)
		}
	})
}
