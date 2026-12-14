package rex

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestSetupServer(t *testing.T) {
	t.Run("skips when rex is not installed", func(t *testing.T) {
		var out bytes.Buffer
		err := SetupServer(context.Background(), ServerOptions{}, ServerDependencies{
			GOOS:   "linux",
			Lookup: func(string) error { return errors.New("not found") },
			Run: func(context.Context, string, ...string) ([]byte, error) {
				t.Fatal("unexpected command execution")
				return nil, nil
			},
		}, &out)
		if err != nil {
			t.Fatalf("SetupServer() error = %v, want nil", err)
		}
		if !strings.Contains(out.String(), "rex not found") {
			t.Fatalf("output = %q, want skip message", out.String())
		}
	})

	t.Run("skips on darwin because Rex.app provides the server", func(t *testing.T) {
		var out bytes.Buffer
		err := SetupServer(context.Background(), ServerOptions{}, ServerDependencies{
			GOOS:   "darwin",
			Lookup: func(string) error { return nil },
			Run: func(context.Context, string, ...string) ([]byte, error) {
				t.Fatal("unexpected command execution on darwin")
				return nil, nil
			},
		}, &out)
		if err != nil {
			t.Fatalf("SetupServer() error = %v, want nil", err)
		}
		if !strings.Contains(out.String(), "Rex.app") {
			t.Fatalf("output = %q, want Rex.app guidance", out.String())
		}
	})

	t.Run("skips on unsupported OS", func(t *testing.T) {
		var out bytes.Buffer
		err := SetupServer(context.Background(), ServerOptions{}, ServerDependencies{
			GOOS:   "freebsd",
			Lookup: func(string) error { return nil },
			Run: func(context.Context, string, ...string) ([]byte, error) {
				t.Fatal("unexpected command execution on unsupported OS")
				return nil, nil
			},
		}, &out)
		if err != nil {
			t.Fatalf("SetupServer() error = %v, want nil", err)
		}
		if !strings.Contains(out.String(), "unsupported") {
			t.Fatalf("output = %q, want unsupported OS message", out.String())
		}
	})

	t.Run("skips on linux without systemd", func(t *testing.T) {
		var out bytes.Buffer
		err := SetupServer(context.Background(), ServerOptions{}, ServerDependencies{
			GOOS:       "linux",
			Lookup:     func(string) error { return nil },
			HasSystemd: func() bool { return false },
			Run: func(context.Context, string, ...string) ([]byte, error) {
				t.Fatal("unexpected command execution on linux without systemd")
				return nil, nil
			},
		}, &out)
		if err != nil {
			t.Fatalf("SetupServer() error = %v, want nil", err)
		}
		if !strings.Contains(out.String(), "systemd") || !strings.Contains(out.String(), "skipping") {
			t.Fatalf("output = %q, want systemd skip message", out.String())
		}
	})

	for _, goos := range []string{"linux", "windows"} {
		t.Run("runs rex server install on "+goos, func(t *testing.T) {
			cases := []struct {
				name    string
				options ServerOptions
				want    []string
			}{
				{
					name:    "default",
					options: ServerOptions{},
					want:    []string{"server", "install"},
				},
				{
					name:    "user",
					options: ServerOptions{User: true},
					want:    []string{"server", "install", "--user"},
				},
				{
					name:    "extra args",
					options: ServerOptions{ExtraArgs: []string{"--tailscale"}},
					want:    []string{"server", "install", "--", "--tailscale"},
				},
				{
					name:    "user and extra args",
					options: ServerOptions{User: true, ExtraArgs: []string{"--tailscale", "--log-level", "debug"}},
					want:    []string{"server", "install", "--user", "--", "--tailscale", "--log-level", "debug"},
				},
			}
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					var gotName string
					var gotArgs []string
					var out bytes.Buffer
					err := SetupServer(context.Background(), tc.options, ServerDependencies{
						GOOS:       goos,
						Lookup:     func(string) error { return nil },
						HasSystemd: func() bool { return goos == "linux" },
						Run: func(_ context.Context, name string, args ...string) ([]byte, error) {
							gotName, gotArgs = name, args
							return []byte("installed\n"), nil
						},
					}, &out)
					if err != nil {
						t.Fatalf("SetupServer() error = %v", err)
					}
					if gotName != "rex" || !reflect.DeepEqual(gotArgs, tc.want) {
						t.Fatalf("command = %q %v, want rex %v", gotName, gotArgs, tc.want)
					}
					if !strings.Contains(out.String(), "installed") {
						t.Fatalf("output = %q, want command output", out.String())
					}
				})
			}
		})
	}

	t.Run("propagates command error", func(t *testing.T) {
		wantErr := errors.New("permission denied")
		var out bytes.Buffer
		err := SetupServer(context.Background(), ServerOptions{}, ServerDependencies{
			GOOS:       "linux",
			Lookup:     func(string) error { return nil },
			HasSystemd: func() bool { return true },
			Run: func(context.Context, string, ...string) ([]byte, error) {
				return []byte("install failed\n"), wantErr
			},
		}, &out)
		if !errors.Is(err, wantErr) {
			t.Fatalf("SetupServer() error = %v, want %v", err, wantErr)
		}
		if !strings.Contains(out.String(), "install failed") {
			t.Fatalf("output = %q, want command output on failure", out.String())
		}
	})
}

func TestHasSystemdAt(t *testing.T) {
	dir := t.TempDir()
	if !hasSystemdAt(dir) {
		t.Fatalf("hasSystemdAt(%q) = false, want true", dir)
	}

	regularFile := filepath.Join(dir, "not-a-dir")
	if err := os.WriteFile(regularFile, []byte("ok"), 0o600); err != nil {
		t.Fatal(err)
	}
	if hasSystemdAt(regularFile) {
		t.Fatalf("hasSystemdAt(%q) = true, want false for regular file", regularFile)
	}

	missing := filepath.Join(dir, "missing")
	if hasSystemdAt(missing) {
		t.Fatalf("hasSystemdAt(%q) = true, want false for missing path", missing)
	}
}
