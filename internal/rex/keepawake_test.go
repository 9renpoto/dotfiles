package rex

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestRenderKeepAwakePlist(t *testing.T) {
	t.Run("renders valid launchd plist", func(t *testing.T) {
		home := "/tmp/example-home"
		got, err := RenderKeepAwakePlist(home)
		if err != nil {
			t.Fatalf("RenderKeepAwakePlist() error = %v", err)
		}
		var doc any
		if err := xml.Unmarshal(got, &doc); err != nil {
			t.Fatalf("rendered plist is not valid XML: %v\n%s", err, got)
		}
		text := string(got)
		for _, want := range []string{
			KeepAwakeLabel,
			"/bin/sh",
			filepath.ToSlash(KeepAwakeScriptPath(home)),
			"/usr/local/bin",
			"/opt/homebrew/bin",
			"<key>RunAtLoad</key>",
			"<key>KeepAlive</key>",
			"<key>ProcessType</key>",
			"<string>Background</string>",
			"<key>StandardOutPath</key>",
			"<string>/dev/null</string>",
			"<key>StandardErrorPath</key>",
			filepath.ToSlash(KeepAwakeLogPath(home)),
		} {
			if !strings.Contains(text, want) {
				t.Fatalf("plist missing %q:\n%s", want, text)
			}
		}
	})

	t.Run("escapes XML special characters in home path", func(t *testing.T) {
		home := "/tmp/user&<name>"
		got, err := RenderKeepAwakePlist(home)
		if err != nil {
			t.Fatalf("RenderKeepAwakePlist() error = %v", err)
		}
		var doc any
		if err := xml.Unmarshal(got, &doc); err != nil {
			t.Fatalf("rendered plist with special chars is not valid XML: %v\n%s", err, got)
		}
		if !strings.Contains(string(got), "/tmp/user&amp;&lt;name&gt;/.config/rex/keepawake.sh") {
			t.Fatalf("expected XML-escaped script path in plist:\n%s", got)
		}
	})
}

func TestSetupKeepAwake(t *testing.T) {
	for _, goos := range []string{"linux", "windows"} {
		t.Run("skips on "+goos, func(t *testing.T) {
			var out bytes.Buffer
			err := SetupKeepAwake(context.Background(), t.TempDir(), KeepAwakeDependencies{
				GOOS:   goos,
				UID:    501,
				Lookup: func(string) error { return nil },
				Run: func(context.Context, string, ...string) ([]byte, error) {
					t.Fatal("unexpected command execution")
					return nil, nil
				},
			}, &out)
			if err != nil {
				t.Fatalf("SetupKeepAwake() error = %v, want nil", err)
			}
			if !strings.Contains(out.String(), "macOS") {
				t.Fatalf("output = %q, want macOS skip message", out.String())
			}
		})
	}

	t.Run("rejects root on darwin", func(t *testing.T) {
		var out bytes.Buffer
		err := SetupKeepAwake(context.Background(), t.TempDir(), KeepAwakeDependencies{
			GOOS:   "darwin",
			UID:    0,
			Lookup: func(string) error { return nil },
			Run: func(context.Context, string, ...string) ([]byte, error) {
				t.Fatal("unexpected command execution")
				return nil, nil
			},
		}, &out)
		if err == nil {
			t.Fatal("expected error for UID 0")
		}
	})

	t.Run("skips when rex is not installed", func(t *testing.T) {
		var out bytes.Buffer
		err := SetupKeepAwake(context.Background(), t.TempDir(), KeepAwakeDependencies{
			GOOS:   "darwin",
			UID:    501,
			Lookup: func(string) error { return errors.New("not found") },
			Run: func(context.Context, string, ...string) ([]byte, error) {
				t.Fatal("unexpected command execution")
				return nil, nil
			},
		}, &out)
		if err != nil {
			t.Fatalf("SetupKeepAwake() error = %v, want nil", err)
		}
		if !strings.Contains(out.String(), "rex not found") {
			t.Fatalf("output = %q, want rex not found skip message", out.String())
		}
	})

	t.Run("fails when keepawake.sh is missing", func(t *testing.T) {
		var out bytes.Buffer
		err := SetupKeepAwake(context.Background(), t.TempDir(), KeepAwakeDependencies{
			GOOS:   "darwin",
			UID:    501,
			Lookup: func(string) error { return nil },
			Run: func(context.Context, string, ...string) ([]byte, error) {
				t.Fatal("unexpected command execution")
				return nil, nil
			},
		}, &out)
		if err == nil {
			t.Fatal("expected error when keepawake.sh does not exist")
		}
	})

	t.Run("fresh install writes plist and bootstraps service", func(t *testing.T) {
		home := t.TempDir()
		writeKeepAwakeScript(t, home)
		var calls [][]string
		var out bytes.Buffer
		err := SetupKeepAwake(context.Background(), home, KeepAwakeDependencies{
			GOOS:   "darwin",
			UID:    501,
			Lookup: func(string) error { return nil },
			Run: func(_ context.Context, name string, args ...string) ([]byte, error) {
				calls = append(calls, append([]string{name}, args...))
				if len(args) > 0 && args[0] == "print" {
					return nil, errors.New("not loaded")
				}
				return nil, nil
			},
		}, &out)
		if err != nil {
			t.Fatalf("SetupKeepAwake() error = %v", err)
		}
		plistPath := KeepAwakePlistPath(home)
		info, err := os.Stat(plistPath)
		if err != nil {
			t.Fatalf("expected plist at %s: %v", plistPath, err)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm() != 0o644 {
			t.Fatalf("plist mode = %o, want 0644", info.Mode().Perm())
		}
		if _, err := os.Stat(filepath.Dir(KeepAwakeLogPath(home))); err != nil {
			t.Fatalf("expected logs directory: %v", err)
		}
		target := "gui/501/" + KeepAwakeLabel
		want := [][]string{
			{"launchctl", "print", target},
			{"launchctl", "bootstrap", "gui/501", plistPath},
		}
		if !reflect.DeepEqual(calls, want) {
			t.Fatalf("calls = %q, want %q", calls, want)
		}
	})

	t.Run("repeat install with unchanged plist and loaded service kickstarts", func(t *testing.T) {
		home := t.TempDir()
		writeKeepAwakeScript(t, home)
		plistPath := KeepAwakePlistPath(home)
		if err := os.MkdirAll(filepath.Dir(plistPath), 0o755); err != nil {
			t.Fatal(err)
		}
		plist, err := RenderKeepAwakePlist(home)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(plistPath, plist, 0o644); err != nil {
			t.Fatal(err)
		}
		var calls [][]string
		var out bytes.Buffer
		err = SetupKeepAwake(context.Background(), home, KeepAwakeDependencies{
			GOOS:   "darwin",
			UID:    501,
			Lookup: func(string) error { return nil },
			Run: func(_ context.Context, name string, args ...string) ([]byte, error) {
				calls = append(calls, append([]string{name}, args...))
				return nil, nil
			},
		}, &out)
		if err != nil {
			t.Fatalf("SetupKeepAwake() error = %v", err)
		}
		target := "gui/501/" + KeepAwakeLabel
		want := [][]string{
			{"launchctl", "print", target},
			{"launchctl", "kickstart", "-k", target},
		}
		if !reflect.DeepEqual(calls, want) {
			t.Fatalf("calls = %q, want %q", calls, want)
		}
	})

	t.Run("repeat install with modified plist and loaded service reloads via bootout and bootstrap", func(t *testing.T) {
		home := t.TempDir()
		writeKeepAwakeScript(t, home)
		plistPath := KeepAwakePlistPath(home)
		if err := os.MkdirAll(filepath.Dir(plistPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(plistPath, []byte("stale plist"), 0o644); err != nil {
			t.Fatal(err)
		}
		var calls [][]string
		var out bytes.Buffer
		err := SetupKeepAwake(context.Background(), home, KeepAwakeDependencies{
			GOOS:   "darwin",
			UID:    501,
			Lookup: func(string) error { return nil },
			Run: func(_ context.Context, name string, args ...string) ([]byte, error) {
				calls = append(calls, append([]string{name}, args...))
				return nil, nil
			},
		}, &out)
		if err != nil {
			t.Fatalf("SetupKeepAwake() error = %v", err)
		}
		wantPlist, err := RenderKeepAwakePlist(home)
		if err != nil {
			t.Fatal(err)
		}
		gotPlist, err := os.ReadFile(plistPath)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(gotPlist, wantPlist) {
			t.Fatalf("plist was not updated")
		}
		target := "gui/501/" + KeepAwakeLabel
		want := [][]string{
			{"launchctl", "print", target},
			{"launchctl", "bootout", target},
			{"launchctl", "bootstrap", "gui/501", plistPath},
		}
		if !reflect.DeepEqual(calls, want) {
			t.Fatalf("calls = %q, want %q", calls, want)
		}
	})

	t.Run("propagates bootstrap error with output", func(t *testing.T) {
		home := t.TempDir()
		writeKeepAwakeScript(t, home)
		wantErr := errors.New("bootstrap failed")
		var out bytes.Buffer
		err := SetupKeepAwake(context.Background(), home, KeepAwakeDependencies{
			GOOS:   "darwin",
			UID:    501,
			Lookup: func(string) error { return nil },
			Run: func(_ context.Context, _ string, args ...string) ([]byte, error) {
				if len(args) > 0 && args[0] == "print" {
					return nil, errors.New("not loaded")
				}
				return []byte("Bootstrap failed: 5: Input/output error\n"), wantErr
			},
		}, &out)
		if !errors.Is(err, wantErr) {
			t.Fatalf("SetupKeepAwake() error = %v, want %v", err, wantErr)
		}
		if !strings.Contains(out.String(), "Bootstrap failed") {
			t.Fatalf("output = %q, want command output", out.String())
		}
	})

	t.Run("propagates kickstart error with output", func(t *testing.T) {
		home := t.TempDir()
		writeKeepAwakeScript(t, home)
		plistPath := KeepAwakePlistPath(home)
		if err := os.MkdirAll(filepath.Dir(plistPath), 0o755); err != nil {
			t.Fatal(err)
		}
		plist, err := RenderKeepAwakePlist(home)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(plistPath, plist, 0o644); err != nil {
			t.Fatal(err)
		}
		wantErr := errors.New("kickstart failed")
		var out bytes.Buffer
		err = SetupKeepAwake(context.Background(), home, KeepAwakeDependencies{
			GOOS:   "darwin",
			UID:    501,
			Lookup: func(string) error { return nil },
			Run: func(_ context.Context, _ string, args ...string) ([]byte, error) {
				if len(args) > 0 && args[0] == "kickstart" {
					return []byte("kickstart denied\n"), wantErr
				}
				return nil, nil
			},
		}, &out)
		if !errors.Is(err, wantErr) {
			t.Fatalf("SetupKeepAwake() error = %v, want %v", err, wantErr)
		}
		if !strings.Contains(out.String(), "kickstart denied") {
			t.Fatalf("output = %q, want command output", out.String())
		}
	})
}

func TestUninstallKeepAwake(t *testing.T) {
	t.Run("skips on non-darwin", func(t *testing.T) {
		home := t.TempDir()
		var out bytes.Buffer
		err := UninstallKeepAwake(context.Background(), home, KeepAwakeDependencies{
			GOOS: "linux",
			UID:  501,
			Run: func(context.Context, string, ...string) ([]byte, error) {
				t.Fatal("unexpected command execution")
				return nil, nil
			},
		}, &out)
		if err != nil {
			t.Fatalf("UninstallKeepAwake() error = %v, want nil", err)
		}
		if _, err := os.Stat(KeepAwakeDisabledPath(home, "")); !os.IsNotExist(err) {
			t.Fatalf("expected no opt-out marker on non-darwin, stat err = %v", err)
		}
	})

	t.Run("rejects root on darwin", func(t *testing.T) {
		home := t.TempDir()
		var out bytes.Buffer
		err := UninstallKeepAwake(context.Background(), home, KeepAwakeDependencies{
			GOOS: "darwin",
			UID:  0,
			Run: func(context.Context, string, ...string) ([]byte, error) {
				t.Fatal("unexpected command execution")
				return nil, nil
			},
		}, &out)
		if err == nil {
			t.Fatal("expected error for UID 0")
		}
		if _, err := os.Stat(KeepAwakeDisabledPath(home, "")); !os.IsNotExist(err) {
			t.Fatalf("expected no opt-out marker on root failure, stat err = %v", err)
		}
	})

	t.Run("boots out service, removes plist, and writes opt-out marker", func(t *testing.T) {
		home := t.TempDir()
		xdgState := t.TempDir()
		plistPath := KeepAwakePlistPath(home)
		if err := os.MkdirAll(filepath.Dir(plistPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(plistPath, []byte("plist"), 0o644); err != nil {
			t.Fatal(err)
		}
		var calls [][]string
		var out bytes.Buffer
		err := UninstallKeepAwake(context.Background(), home, KeepAwakeDependencies{
			GOOS:         "darwin",
			UID:          501,
			XDGStateHome: xdgState,
			Run: func(_ context.Context, name string, args ...string) ([]byte, error) {
				calls = append(calls, append([]string{name}, args...))
				return nil, nil
			},
		}, &out)
		if err != nil {
			t.Fatalf("UninstallKeepAwake() error = %v", err)
		}
		if _, err := os.Stat(plistPath); !os.IsNotExist(err) {
			t.Fatalf("expected plist to be removed, stat err = %v", err)
		}
		if _, err := os.Stat(KeepAwakeDisabledPath(home, xdgState)); err != nil {
			t.Fatalf("expected opt-out marker at %s: %v", KeepAwakeDisabledPath(home, xdgState), err)
		}
		want := [][]string{{"launchctl", "bootout", "gui/501/" + KeepAwakeLabel}}
		if !reflect.DeepEqual(calls, want) {
			t.Fatalf("calls = %q, want %q", calls, want)
		}
	})

	t.Run("succeeds when service is not loaded and plist is absent", func(t *testing.T) {
		var out bytes.Buffer
		err := UninstallKeepAwake(context.Background(), t.TempDir(), KeepAwakeDependencies{
			GOOS: "darwin",
			UID:  501,
			Run: func(context.Context, string, ...string) ([]byte, error) {
				return nil, errors.New("Could not find service")
			},
		}, &out)
		if err != nil {
			t.Fatalf("UninstallKeepAwake() error = %v, want nil", err)
		}
	})
}

func TestStatusKeepAwake(t *testing.T) {
	t.Run("skips on non-darwin", func(t *testing.T) {
		var out bytes.Buffer
		err := StatusKeepAwake(context.Background(), t.TempDir(), KeepAwakeDependencies{
			GOOS: "windows",
			UID:  501,
			Run: func(context.Context, string, ...string) ([]byte, error) {
				t.Fatal("unexpected command execution")
				return nil, nil
			},
		}, &out)
		if err != nil {
			t.Fatalf("StatusKeepAwake() error = %v, want nil", err)
		}
	})

	t.Run("reports installed and loaded", func(t *testing.T) {
		home := t.TempDir()
		plistPath := KeepAwakePlistPath(home)
		if err := os.MkdirAll(filepath.Dir(plistPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(plistPath, []byte("plist"), 0o644); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		err := StatusKeepAwake(context.Background(), home, KeepAwakeDependencies{
			GOOS: "darwin",
			UID:  501,
			Run: func(_ context.Context, _ string, args ...string) ([]byte, error) {
				if !reflect.DeepEqual(args, []string{"print", "gui/501/" + KeepAwakeLabel}) {
					t.Fatalf("unexpected args %v", args)
				}
				return []byte("state = running\n"), nil
			},
		}, &out)
		if err != nil {
			t.Fatalf("StatusKeepAwake() error = %v", err)
		}
		if !strings.Contains(out.String(), "installed") || !strings.Contains(out.String(), "loaded") || !strings.Contains(out.String(), "auto-setup enabled") {
			t.Fatalf("output = %q, want installed, loaded, and auto-setup enabled status", out.String())
		}
	})

	t.Run("reports missing plist, not loaded, and auto-setup disabled", func(t *testing.T) {
		home := t.TempDir()
		disabledPath := KeepAwakeDisabledPath(home, "")
		if err := os.MkdirAll(filepath.Dir(disabledPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(disabledPath, []byte("disabled\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		err := StatusKeepAwake(context.Background(), home, KeepAwakeDependencies{
			GOOS: "darwin",
			UID:  501,
			Run: func(context.Context, string, ...string) ([]byte, error) {
				return nil, errors.New("not loaded")
			},
		}, &out)
		if err != nil {
			t.Fatalf("StatusKeepAwake() error = %v", err)
		}
		if !strings.Contains(out.String(), "missing") || !strings.Contains(out.String(), "not loaded") || !strings.Contains(out.String(), "auto-setup disabled") {
			t.Fatalf("output = %q, want missing, not loaded, and auto-setup disabled status", out.String())
		}
	})
}

func TestKeepAwakeDisabledPath(t *testing.T) {
	home := filepath.Join(string(filepath.Separator), "tmp", "example-home")
	if got, want := KeepAwakeDisabledPath(home, ""), filepath.Join(home, ".local", "state", "mise-dotfiles", "rex-keepawake-disabled"); got != want {
		t.Fatalf("KeepAwakeDisabledPath(home, \"\") = %q, want %q", got, want)
	}
	xdg := filepath.Join(string(filepath.Separator), "tmp", "custom-state")
	if got, want := KeepAwakeDisabledPath(home, xdg), filepath.Join(xdg, "mise-dotfiles", "rex-keepawake-disabled"); got != want {
		t.Fatalf("KeepAwakeDisabledPath(home, xdg) = %q, want %q", got, want)
	}
}

func TestManageKeepAwake(t *testing.T) {
	t.Run("rejects conflicting flags", func(t *testing.T) {
		for _, opts := range []KeepAwakeOptions{
			{Status: true, Uninstall: true},
			{RespectOptOut: true, Status: true},
			{RespectOptOut: true, Uninstall: true},
		} {
			if err := ManageKeepAwake(context.Background(), opts, t.TempDir(), KeepAwakeDependencies{GOOS: "darwin", UID: 501}, &bytes.Buffer{}); err == nil {
				t.Fatalf("expected error for conflicting options %+v", opts)
			}
		}
	})

	t.Run("respects opt-out after uninstall and clears opt-out on explicit setup", func(t *testing.T) {
		home := t.TempDir()
		writeKeepAwakeScript(t, home)
		var loaded bool
		var calls [][]string
		deps := KeepAwakeDependencies{
			GOOS:   "darwin",
			UID:    501,
			Lookup: func(string) error { return nil },
			Run: func(_ context.Context, name string, args ...string) ([]byte, error) {
				calls = append(calls, append([]string{name}, args...))
				if len(args) > 0 && args[0] == "print" && !loaded {
					return nil, errors.New("not loaded")
				}
				if len(args) > 0 && args[0] == "bootstrap" {
					loaded = true
				}
				if len(args) > 0 && args[0] == "bootout" {
					loaded = false
				}
				return nil, nil
			},
		}

		// Explicit uninstall writes opt-out marker.
		if err := ManageKeepAwake(context.Background(), KeepAwakeOptions{Uninstall: true}, home, deps, &bytes.Buffer{}); err != nil {
			t.Fatalf("uninstall error = %v", err)
		}
		calls = nil

		// Routine integrate call with RespectOptOut skips without touching launchctl or plist.
		var out bytes.Buffer
		if err := ManageKeepAwake(context.Background(), KeepAwakeOptions{RespectOptOut: true}, home, deps, &out); err != nil {
			t.Fatalf("RespectOptOut error = %v", err)
		}
		if len(calls) != 0 {
			t.Fatalf("expected no commands when opted out, got %q", calls)
		}
		if _, err := os.Stat(KeepAwakePlistPath(home)); !os.IsNotExist(err) {
			t.Fatalf("expected plist to remain absent when opted out, stat err = %v", err)
		}
		if !strings.Contains(out.String(), "mise run rex-keepawake") {
			t.Fatalf("output = %q, want re-enable instruction", out.String())
		}

		// Explicit setup clears opt-out marker and installs LaunchAgent.
		if err := ManageKeepAwake(context.Background(), KeepAwakeOptions{}, home, deps, &bytes.Buffer{}); err != nil {
			t.Fatalf("explicit setup error = %v", err)
		}
		if _, err := os.Stat(KeepAwakeDisabledPath(home, "")); !os.IsNotExist(err) {
			t.Fatalf("expected opt-out marker to be removed on explicit setup, stat err = %v", err)
		}
		if _, err := os.Stat(KeepAwakePlistPath(home)); err != nil {
			t.Fatalf("expected plist after explicit setup: %v", err)
		}

		// Subsequent RespectOptOut runs setup normally once marker is cleared.
		calls = nil
		if err := ManageKeepAwake(context.Background(), KeepAwakeOptions{RespectOptOut: true}, home, deps, &bytes.Buffer{}); err != nil {
			t.Fatalf("RespectOptOut after re-enable error = %v", err)
		}
		if len(calls) == 0 {
			t.Fatal("expected launchctl calls after opt-out was cleared")
		}
	})

	t.Run("dispatches setup, status, and uninstall", func(t *testing.T) {
		home := t.TempDir()
		writeKeepAwakeScript(t, home)
		deps := KeepAwakeDependencies{
			GOOS:   "darwin",
			UID:    501,
			Lookup: func(string) error { return nil },
			Run: func(_ context.Context, _ string, args ...string) ([]byte, error) {
				if len(args) > 0 && args[0] == "print" {
					return nil, errors.New("not loaded")
				}
				return nil, nil
			},
		}
		if err := ManageKeepAwake(context.Background(), KeepAwakeOptions{}, home, deps, &bytes.Buffer{}); err != nil {
			t.Fatalf("setup dispatch error = %v", err)
		}
		if err := ManageKeepAwake(context.Background(), KeepAwakeOptions{Status: true}, home, deps, &bytes.Buffer{}); err != nil {
			t.Fatalf("status dispatch error = %v", err)
		}
		if err := ManageKeepAwake(context.Background(), KeepAwakeOptions{Uninstall: true}, home, deps, &bytes.Buffer{}); err != nil {
			t.Fatalf("uninstall dispatch error = %v", err)
		}
	})
}

func writeKeepAwakeScript(t *testing.T, home string) {
	t.Helper()
	path := KeepAwakeScriptPath(home)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}
