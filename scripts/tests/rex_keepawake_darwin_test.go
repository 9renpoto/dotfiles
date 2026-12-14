//go:build darwin

package tests

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func waitForCondition(t *testing.T, timeout time.Duration, description string, fn func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if fn() {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", description)
}

func lineCount(path string) int {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return 0
	}
	return len(strings.Split(trimmed, "\n"))
}

func readPIDFile(t *testing.T, path string) int {
	t.Helper()
	data := read(t, path)
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		t.Fatalf("invalid PID in %s (%q): %v", path, data, err)
	}
	return pid
}

func TestRexKeepAwakeScript(t *testing.T) {
	dir := t.TempDir()
	stateFile := filepath.Join(dir, "rex-state")
	pollsFile := filepath.Join(dir, "rex-polls")
	pidFile := filepath.Join(dir, "caffeinate.pid")
	startsFile := filepath.Join(dir, "caffeinate.starts")
	argsFile := filepath.Join(dir, "caffeinate.args")
	exitsFile := filepath.Join(dir, "caffeinate.exits")

	if err := os.WriteFile(stateFile, []byte("down"), 0o600); err != nil {
		t.Fatal(err)
	}

	fakeRex := filepath.Join(dir, "rex")
	fakeRexScript := "#!/bin/sh\n" +
		"printf 'poll\\n' >> '" + pollsFile + "'\n" +
		"state=$(cat '" + stateFile + "' 2>/dev/null || printf 'empty')\n" +
		"case \"$state\" in\n" +
		"  down) exit 1 ;;\n" +
		"  active) printf 'sess-1\\n' ;;\n" +
		"  *) ;;\n" +
		"esac\n"
	if err := os.WriteFile(fakeRex, []byte(fakeRexScript), 0o755); err != nil {
		t.Fatal(err)
	}

	fakeCaffeinate := filepath.Join(dir, "caffeinate")
	fakeCaffeinateScript := "#!/bin/sh\n" +
		"sleep_pid=''\n" +
		"cleanup() {\n" +
		"  if [ -n \"$sleep_pid\" ]; then\n" +
		"    kill \"$sleep_pid\" 2>/dev/null || true\n" +
		"    wait \"$sleep_pid\" 2>/dev/null || true\n" +
		"  fi\n" +
		"  printf '%s\\n' \"$$\" >> '" + exitsFile + "'\n" +
		"  exit 0\n" +
		"}\n" +
		"trap cleanup TERM INT HUP\n" +
		"printf '%s\\n' \"$*\" >> '" + argsFile + "'\n" +
		"printf '%s\\n' \"$$\" > '" + pidFile + "'\n" +
		"printf '%s\\n' \"$$\" >> '" + startsFile + "'\n" +
		"while :; do\n" +
		"  sleep 1 &\n" +
		"  sleep_pid=$!\n" +
		"  wait \"$sleep_pid\" 2>/dev/null || true\n" +
		"  sleep_pid=''\n" +
		"done\n"
	if err := os.WriteFile(fakeCaffeinate, []byte(fakeCaffeinateScript), 0o755); err != nil {
		t.Fatal(err)
	}

	scriptPath := filepath.Join(repository(t), "home/.config/rex/keepawake.sh")
	cmd := exec.Command("/bin/sh", scriptPath)
	cmd.Env = append(os.Environ(),
		"REX_KEEPAWAKE_INTERVAL=0.1",
		"REX_BIN="+fakeRex,
		"CAFFEINATE_BIN="+fakeCaffeinate,
	)
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Start(); err != nil {
		t.Fatalf("start keepawake.sh: %v", err)
	}

	waitDone := make(chan error, 1)
	go func() {
		waitDone <- cmd.Wait()
	}()
	t.Cleanup(func() {
		if cmd.Process != nil {
			_ = cmd.Process.Signal(syscall.SIGKILL)
		}
		select {
		case <-waitDone:
		case <-time.After(time.Second):
		}
	})

	// 1. When rex fails or prints no sessions, caffeinate must not start.
	waitForCondition(t, 3*time.Second, "two failed rex polls", func() bool {
		return lineCount(pollsFile) >= 2
	})
	if lineCount(startsFile) != 0 {
		t.Fatalf("caffeinate started unexpectedly while rex exited non-zero")
	}

	if err := os.WriteFile(stateFile, []byte("empty"), 0o600); err != nil {
		t.Fatal(err)
	}
	basePolls := lineCount(pollsFile)
	waitForCondition(t, 3*time.Second, "two empty rex polls", func() bool {
		return lineCount(pollsFile) >= basePolls+2
	})
	if lineCount(startsFile) != 0 {
		t.Fatalf("caffeinate started unexpectedly while rex had no sessions")
	}

	// 2. When a session is active, caffeinate -i starts once and stays alive across polls.
	if err := os.WriteFile(stateFile, []byte("active"), 0o600); err != nil {
		t.Fatal(err)
	}
	waitForCondition(t, 3*time.Second, "caffeinate start", func() bool {
		return lineCount(startsFile) == 1
	})
	if gotArgs := strings.TrimSpace(string(read(t, argsFile))); gotArgs != "-i" {
		t.Fatalf("caffeinate args = %q, want -i", gotArgs)
	}
	pid1 := readPIDFile(t, pidFile)
	activePolls := lineCount(pollsFile)
	waitForCondition(t, 3*time.Second, "multiple active polls", func() bool {
		return lineCount(pollsFile) >= activePolls+3
	})
	if lineCount(startsFile) != 1 {
		t.Fatalf("caffeinate restarted unexpectedly: starts=%d", lineCount(startsFile))
	}
	if err := syscall.Kill(pid1, 0); err != nil {
		t.Fatalf("caffeinate pid %d is not alive: %v", pid1, err)
	}

	// 3. When sessions disappear, caffeinate is terminated promptly.
	if err := os.WriteFile(stateFile, []byte("empty"), 0o600); err != nil {
		t.Fatal(err)
	}
	waitForCondition(t, 3*time.Second, "caffeinate exit after sessions end", func() bool {
		return lineCount(exitsFile) == 1
	})
	waitForCondition(t, 2*time.Second, "caffeinate pid1 gone", func() bool {
		return syscall.Kill(pid1, 0) != nil
	})

	// 4. When active again and watcher receives SIGTERM, both exit cleanly.
	if err := os.WriteFile(stateFile, []byte("active"), 0o600); err != nil {
		t.Fatal(err)
	}
	waitForCondition(t, 3*time.Second, "second caffeinate start", func() bool {
		return lineCount(startsFile) == 2
	})
	pid2 := readPIDFile(t, pidFile)
	if pid2 == pid1 {
		t.Fatalf("expected new caffeinate PID, got %d again", pid2)
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatalf("signal SIGTERM: %v", err)
	}
	select {
	case err := <-waitDone:
		if err != nil {
			t.Fatalf("keepawake.sh exit error = %v\noutput:\n%s", err, output.String())
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("keepawake.sh did not exit promptly on SIGTERM\noutput:\n%s", output.String())
	}
	waitForCondition(t, 2*time.Second, "second caffeinate exit on SIGTERM", func() bool {
		return lineCount(exitsFile) == 2 && syscall.Kill(pid2, 0) != nil
	})
}
