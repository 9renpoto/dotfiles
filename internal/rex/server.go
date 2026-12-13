package rex

import (
	"context"
	"fmt"
	"io"
)

// ServerOptions configures local Rex server registration.
type ServerOptions struct {
	User      bool
	ExtraArgs []string
}

// ServerDependencies injects platform inspection and command execution for server setup.
type ServerDependencies struct {
	GOOS   string
	Lookup func(string) error
	Run    Runner
}

// SetupServer registers the local Rex server on Linux and Windows when `rex` is installed.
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
	case "linux", "windows":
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
