package rex

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

const (
	// KeepAwakeLabel is the launchd job label for the macOS Rex keep-awake agent.
	KeepAwakeLabel = "com.9renpoto.dotfiles.rex-keepawake"

	keepAwakeDefaultPath = "/usr/local/bin:/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin"
)

// KeepAwakeOptions selects the action for managing the macOS keep-awake LaunchAgent.
type KeepAwakeOptions struct {
	Uninstall     bool
	Status        bool
	RespectOptOut bool
}

// KeepAwakeDependencies injects platform checks and command execution for LaunchAgent management.
type KeepAwakeDependencies struct {
	GOOS         string
	UID          int
	XDGStateHome string
	Lookup       func(string) error
	Run          Runner
}

// KeepAwakeScriptPath returns the deployed watcher script path under home.
func KeepAwakeScriptPath(home string) string {
	return filepath.Join(home, ".config", "rex", "keepawake.sh")
}

// KeepAwakePlistPath returns the user LaunchAgent plist path under home.
func KeepAwakePlistPath(home string) string {
	return filepath.Join(home, "Library", "LaunchAgents", KeepAwakeLabel+".plist")
}

// KeepAwakeLogPath returns the LaunchAgent standard error log path under home.
func KeepAwakeLogPath(home string) string {
	return filepath.Join(home, "Library", "Logs", "rex-keepawake.log")
}

// KeepAwakeDisabledPath returns the persistent opt-out marker path for macOS auto-setup.
func KeepAwakeDisabledPath(home, xdgStateHome string) string {
	state := xdgStateHome
	if state == "" {
		state = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(state, "mise-dotfiles", "rex-keepawake-disabled")
}

func xmlEscapeString(value string) (string, error) {
	var buf bytes.Buffer
	if err := xml.EscapeText(&buf, []byte(value)); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// RenderKeepAwakePlist renders the macOS launchd plist for the Rex keep-awake watcher.
func RenderKeepAwakePlist(home string) ([]byte, error) {
	label, err := xmlEscapeString(KeepAwakeLabel)
	if err != nil {
		return nil, err
	}
	scriptPath, err := xmlEscapeString(filepath.ToSlash(KeepAwakeScriptPath(home)))
	if err != nil {
		return nil, err
	}
	logPath, err := xmlEscapeString(filepath.ToSlash(KeepAwakeLogPath(home)))
	if err != nil {
		return nil, err
	}
	pathEnv, err := xmlEscapeString(keepAwakeDefaultPath)
	if err != nil {
		return nil, err
	}

	content := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>%s</string>
	<key>ProgramArguments</key>
	<array>
		<string>/bin/sh</string>
		<string>%s</string>
	</array>
	<key>EnvironmentVariables</key>
	<dict>
		<key>PATH</key>
		<string>%s</string>
	</dict>
	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<true/>
	<key>ProcessType</key>
	<string>Background</string>
	<key>StandardOutPath</key>
	<string>/dev/null</string>
	<key>StandardErrorPath</key>
	<string>%s</string>
</dict>
</plist>
`, label, scriptPath, pathEnv, logPath)
	return []byte(content), nil
}

func keepAwakeRunner(run Runner) Runner {
	if run != nil {
		return run
	}
	return func(ctx context.Context, name string, args ...string) ([]byte, error) {
		return exec.CommandContext(ctx, name, args...).CombinedOutput()
	}
}

func keepAwakeServiceTarget(uid int) (domain, target string) {
	domain = fmt.Sprintf("gui/%d", uid)
	return domain, domain + "/" + KeepAwakeLabel
}

func validateDarwinUser(deps KeepAwakeDependencies, action string, output io.Writer) (bool, error) {
	if deps.GOOS != "darwin" {
		fmt.Fprintf(output, "Rex keep-awake LaunchAgent is only supported on macOS; skipping %s.\n", action)
		return false, nil
	}
	if deps.UID == 0 {
		return false, fmt.Errorf("do not %s Rex keep-awake LaunchAgent as root", action)
	}
	return true, nil
}

func clearKeepAwakeOptOut(home, xdgStateHome string) error {
	if err := os.Remove(KeepAwakeDisabledPath(home, xdgStateHome)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// ManageKeepAwake dispatches setup, status, or uninstall for the macOS Rex keep-awake LaunchAgent.
func ManageKeepAwake(ctx context.Context, options KeepAwakeOptions, home string, deps KeepAwakeDependencies, output io.Writer) error {
	if options.Status && options.Uninstall {
		return fmt.Errorf("cannot combine --status and --uninstall")
	}
	if options.RespectOptOut && (options.Status || options.Uninstall) {
		return fmt.Errorf("cannot combine opt-out respect with --status or --uninstall")
	}
	if options.Status {
		return StatusKeepAwake(ctx, home, deps, output)
	}
	if options.Uninstall {
		return UninstallKeepAwake(ctx, home, deps, output)
	}
	if options.RespectOptOut {
		ok, err := validateDarwinUser(deps, "configure", output)
		if !ok || err != nil {
			return err
		}
		if _, err := os.Stat(KeepAwakeDisabledPath(home, deps.XDGStateHome)); err == nil {
			fmt.Fprintln(output, "Rex keep-awake LaunchAgent is disabled; skipping setup (run 'mise run rex-keepawake' to re-enable).")
			return nil
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	return SetupKeepAwake(ctx, home, deps, output)
}

// SetupKeepAwake installs or reloads the macOS LaunchAgent when `rex` is installed.
func SetupKeepAwake(ctx context.Context, home string, deps KeepAwakeDependencies, output io.Writer) error {
	ok, err := validateDarwinUser(deps, "configure", output)
	if !ok || err != nil {
		return err
	}
	if deps.Lookup != nil {
		if err := deps.Lookup("rex"); err != nil {
			fmt.Fprintln(output, "rex not found; skipping Rex keep-awake LaunchAgent setup.")
			return nil
		}
	}
	scriptPath := KeepAwakeScriptPath(home)
	info, err := os.Stat(scriptPath)
	if err != nil {
		return fmt.Errorf("Rex keep-awake script %s is missing: %w", scriptPath, err)
	}
	if info.IsDir() {
		return fmt.Errorf("Rex keep-awake script %s is a directory", scriptPath)
	}

	wantPlist, err := RenderKeepAwakePlist(home)
	if err != nil {
		return err
	}
	plistPath := KeepAwakePlistPath(home)
	if err := os.MkdirAll(filepath.Dir(plistPath), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(KeepAwakeLogPath(home)), 0o755); err != nil {
		return err
	}

	existing, readErr := os.ReadFile(plistPath)
	plistUnchanged := readErr == nil && bytes.Equal(existing, wantPlist)

	run := keepAwakeRunner(deps.Run)
	domain, target := keepAwakeServiceTarget(deps.UID)
	_, printErr := run(ctx, "launchctl", "print", target)
	loaded := printErr == nil

	if plistUnchanged && loaded {
		out, err := run(ctx, "launchctl", "kickstart", "-k", target)
		if len(out) > 0 {
			_, _ = output.Write(out)
		}
		if err != nil {
			return fmt.Errorf("launchctl kickstart failed: %w", err)
		}
		if err := clearKeepAwakeOptOut(home, deps.XDGStateHome); err != nil {
			return err
		}
		fmt.Fprintf(output, "Reloaded Rex keep-awake LaunchAgent (%s).\n", KeepAwakeLabel)
		return nil
	}

	if !plistUnchanged {
		if err := os.WriteFile(plistPath, wantPlist, 0o644); err != nil {
			return err
		}
	}
	if loaded {
		out, err := run(ctx, "launchctl", "bootout", target)
		if len(out) > 0 {
			_, _ = output.Write(out)
		}
		if err != nil {
			return fmt.Errorf("launchctl bootout failed: %w", err)
		}
	}

	out, err := run(ctx, "launchctl", "bootstrap", domain, plistPath)
	if len(out) > 0 {
		_, _ = output.Write(out)
	}
	if err != nil {
		return fmt.Errorf("launchctl bootstrap failed: %w", err)
	}
	if err := clearKeepAwakeOptOut(home, deps.XDGStateHome); err != nil {
		return err
	}
	fmt.Fprintf(output, "Configured Rex keep-awake LaunchAgent (%s).\n", KeepAwakeLabel)
	return nil
}

// UninstallKeepAwake unloads and removes the macOS Rex keep-awake LaunchAgent.
func UninstallKeepAwake(ctx context.Context, home string, deps KeepAwakeDependencies, output io.Writer) error {
	ok, err := validateDarwinUser(deps, "uninstall", output)
	if !ok || err != nil {
		return err
	}
	run := keepAwakeRunner(deps.Run)
	_, target := keepAwakeServiceTarget(deps.UID)
	_, _ = run(ctx, "launchctl", "bootout", target)

	plistPath := KeepAwakePlistPath(home)
	if err := os.Remove(plistPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	disabledPath := KeepAwakeDisabledPath(home, deps.XDGStateHome)
	if err := os.MkdirAll(filepath.Dir(disabledPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(disabledPath, []byte("disabled\n"), 0o600); err != nil {
		return err
	}
	fmt.Fprintf(output, "Removed Rex keep-awake LaunchAgent (%s).\n", KeepAwakeLabel)
	return nil
}

// StatusKeepAwake reports plist installation and launchd load state for the Rex keep-awake agent.
func StatusKeepAwake(ctx context.Context, home string, deps KeepAwakeDependencies, output io.Writer) error {
	ok, err := validateDarwinUser(deps, "inspect", output)
	if !ok || err != nil {
		return err
	}
	plistPath := KeepAwakePlistPath(home)
	plistState := "missing"
	if _, err := os.Stat(plistPath); err == nil {
		plistState = "installed"
	} else if !os.IsNotExist(err) {
		return err
	}

	autoSetupState := "auto-setup enabled"
	if _, err := os.Stat(KeepAwakeDisabledPath(home, deps.XDGStateHome)); err == nil {
		autoSetupState = "auto-setup disabled"
	} else if !os.IsNotExist(err) {
		return err
	}

	run := keepAwakeRunner(deps.Run)
	_, target := keepAwakeServiceTarget(deps.UID)
	loadState := "not loaded"
	if _, err := run(ctx, "launchctl", "print", target); err == nil {
		loadState = "loaded"
	}
	fmt.Fprintf(output, "Rex keep-awake LaunchAgent (%s): plist %s (%s), service %s, %s.\n", KeepAwakeLabel, plistState, plistPath, loadState, autoSetupState)
	return nil
}
