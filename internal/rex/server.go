package rex

import (
	"context"
	"fmt"
	"io"
	"os"
)

// ServerOptions configures local Rex server registration.
type ServerOptions struct {
	User      bool
	ExtraArgs []string
}

// ServerDependencies injects platform inspection and command execution for server setup.
type ServerDependencies struct {
	GOOS       string
	Lookup     func(string) error
	HasSystemd func() bool
	Run        Runner
}

func hasSystemdAt(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// DefaultHasSystemd reports whether the local Linux host booted with systemd.
func DefaultHasSystemd() bool {
	return hasSystemdAt("/run/systemd/system")
}

// SetupServer registers the local Rex server on Linux with systemd and Windows when `rex` is installed.
func SetupServer(ctx context.Context, options ServerOptions, deps ServerDependencies, output io.Writer) error {
	if deps.Lookup != nil {
		if err := deps.Lookup("rex"); err != nil {
			fmt.Fprintln(output, "rex not found; skipping Rex server setup.")
			return nil
		}
	}
	switch deps.GOOS {
	case "darwin":
		fmt.Fprintln(output, "macOS uses Rex.app from Brewfile; skipping rex server install.")
		return nil
	case "linux":
		hasSystemd := deps.HasSystemd
		if hasSystemd == nil {
			hasSystemd = DefaultHasSystemd
		}
		if !hasSystemd() {
			fmt.Fprintln(output, "systemd not detected on Linux; skipping rex server install.")
			return nil
		}
	case "windows":
	default:
		fmt.Fprintf(output, "Rex server setup is unsupported on %s; skipping.\n", deps.GOOS)
		return nil
	}
	args := []string{"server", "install"}
	if options.User {
		args = append(args, "--user")
	}
	if len(options.ExtraArgs) > 0 {
		args = append(args, "--")
		args = append(args, options.ExtraArgs...)
	}
	out, err := deps.Run(ctx, "rex", args...)
	if len(out) > 0 {
		_, _ = output.Write(out)
	}
	if err != nil {
		return fmt.Errorf("rex server install failed: %w", err)
	}
	return nil
}
