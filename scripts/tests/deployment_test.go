package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	dotrex "github.com/9renpoto/dotfiles/internal/rex"
)

func repository(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	return root
}
func TestIsolatedEnvKey(t *testing.T) {
	for _, key := range []string{"APPDATA", "AppData", "appdata"} {
		t.Run(key, func(t *testing.T) {
			if !isIsolatedEnvKey(key) {
				t.Fatalf("%q should be removed from the isolated environment", key)
			}
		})
	}
}
func TestIsolateHomePaths(t *testing.T) {
	config := []byte("\"~/.config/tool/config.toml\" = { source = \"home/config.toml\" }\n")
	got := isolateHomePaths(config, "C:\\Users\\runner\\Temp\\home")
	want := "\"C:/Users/runner/Temp/home/.config/tool/config.toml\" = { source = \"home/config.toml\" }\n"
	if string(got) != want {
		t.Fatalf("isolateHomePaths() = %q, want %q", got, want)
	}
}

func TestTerminalConsolidationToRex(t *testing.T) {
	root := repository(t)

	brewfile := string(read(t, filepath.Join(root, "Brewfile")))
	for _, want := range []string{"cask 'rex-app'", "brew 'herdr'"} {
		if !strings.Contains(brewfile, want) {
			t.Fatalf("Brewfile must contain %s", want)
		}
	}
	for _, retired := range []string{
		"cask 'ghostty'",
		"cask 'alacritty'",
		"cask 'font-sf-mono'",
		"cask 'font-udev-gothic-nf'",
		"brew 'tmux'",
	} {
		if strings.Contains(brewfile, retired) {
			t.Fatalf("Brewfile must not contain retired package %s", retired)
		}
	}

	miseConfig := string(read(t, filepath.Join(root, "mise.toml")))
	for _, retired := range []string{
		"tmux-plugins/tpm",
		"home/.config/ghostty",
		"home/.config/alacritty",
		"home/.tmux.conf",
	} {
		if strings.Contains(miseConfig, retired) {
			t.Fatalf("mise.toml must not reference retired config %s", retired)
		}
	}

	winget := string(read(t, filepath.Join(root, "winget-packages.json")))
	if !strings.Contains(winget, "Microsoft.WindowsTerminal") {
		t.Fatal("winget-packages.json must retain Microsoft.WindowsTerminal")
	}
}

func TestPackageManifestsIncludeAntigravityDesktop(t *testing.T) {
	if !strings.Contains(string(read(t, filepath.Join(repository(t), "Brewfile"))), "cask 'antigravity'") {
		t.Fatal("Brewfile does not include the Antigravity desktop cask")
	}

	var manifest struct {
		Sources []struct {
			Packages []struct {
				PackageIdentifier string
			}
		}
	}
	if err := json.Unmarshal(read(t, filepath.Join(repository(t), "winget-packages.json")), &manifest); err != nil {
		t.Fatal(err)
	}
	for _, source := range manifest.Sources {
		for _, pkg := range source.Packages {
			if pkg.PackageIdentifier == "Google.Antigravity" {
				return
			}
		}
	}
	t.Fatal("winget-packages.json does not include the Antigravity desktop package")
}

func isolated(t *testing.T) []string {
	t.Helper()
	home := t.TempDir()
	var env []string
	for _, entry := range os.Environ() {
		key := strings.SplitN(entry, "=", 2)[0]
		if !isIsolatedEnvKey(key) {
			env = append(env, entry)
		}
	}
	return append(env, "HOME="+home, "USERPROFILE="+home, "XDG_CONFIG_HOME="+home+"/.config", "APPDATA="+home+"/AppData/Roaming", "MISE_CONFIG_DIR="+home+"/.config/mise", "MISE_DATA_DIR="+home+"/data", "MISE_CACHE_DIR="+home+"/cache", "MISE_STATE_DIR="+home+"/state", "MISE_SYSTEM_CONFIG_DIR="+home+"/system", "MISE_GLOBAL_CONFIG_FILE="+home+"/global.toml", "MISE_OFFLINE=1")
}
func isIsolatedEnvKey(key string) bool {
	key = strings.ToUpper(key)
	return strings.HasPrefix(key, "MISE_") || strings.HasPrefix(key, "__MISE_") || key == "HOME" || key == "USERPROFILE" || key == "APPDATA" || strings.HasPrefix(key, "XDG_")
}
func isolateHomePaths(config []byte, home string) []byte {
	home = strings.ReplaceAll(home, "\\", "/")
	return bytes.ReplaceAll(config, []byte("~"), []byte(home))
}
func isolatedMiseConfig(t *testing.T, source, destination, home string) {
	t.Helper()
	config := read(t, source)
	if runtime.GOOS == "windows" {
		config = isolateHomePaths(config, home)
	}
	if err := os.WriteFile(destination, config, 0600); err != nil {
		t.Fatal(err)
	}
}
func command(t *testing.T, dir string, env []string, name string, args ...string) string {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return string(out)
}
func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func contains(t *testing.T, path, value string) {
	t.Helper()
	if !bytes.Contains(read(t, path), []byte(value)) {
		t.Fatalf("%s does not contain expected value", filepath.Base(path))
	}
}
func homeOf(env []string) string {
	for _, e := range env {
		if strings.HasPrefix(e, "HOME=") {
			return strings.TrimPrefix(e, "HOME=")
		}
	}
	panic("missing HOME")
}
func copyTree(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, path)
		target := filepath.Join(to, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0600)
	})
	if err != nil {
		t.Fatal(err)
	}
}
func TestDeployment(t *testing.T) {
	sourceRoot := repository(t)
	env := isolated(t)
	home := homeOf(env)
	root := filepath.Join(home, "checkout")
	if err := os.Mkdir(root, 0755); err != nil {
		t.Fatal(err)
	}
	copyTree(t, filepath.Join(sourceRoot, "home"), filepath.Join(root, "home"))
	for _, name := range []string{"mise.toml", "Brewfile", "winget-packages.json"} {
		t.Run("checkout_file/"+name, func(t *testing.T) {
			destination := filepath.Join(root, name)
			if name == "mise.toml" {
				isolatedMiseConfig(t, filepath.Join(sourceRoot, name), destination, home)
			} else if err := os.WriteFile(destination, read(t, filepath.Join(sourceRoot, name)), 0600); err != nil {
				t.Fatal(err)
			}
		})
	}
	env = append(env, "MISE_TRUSTED_CONFIG_PATHS="+root+string(os.PathListSeparator)+home)
	applyOutput := command(t, root, env, "mise", "dot", "apply")
	biome := filepath.Join(home, ".config/biome/biome.json")
	if runtime.GOOS == "darwin" {
		biome = filepath.Join(home, "Library/Application Support/biome/biome.json")
	}
	if runtime.GOOS == "windows" {
		biome = filepath.Join(home, "AppData/Roaming/biome/config/biome.json")
	}
	if _, err := os.Stat(biome); err != nil {
		var deployed []string
		_ = filepath.WalkDir(home, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !entry.IsDir() {
				rel, err := filepath.Rel(home, path)
				if err != nil {
					return err
				}
				deployed = append(deployed, filepath.ToSlash(rel))
			}
			return nil
		})
		var biomeOutput []string
		for _, line := range strings.Split(applyOutput, "\n") {
			if strings.Contains(strings.ToLower(line), "biome") {
				biomeOutput = append(biomeOutput, strings.TrimSpace(line))
			}
		}
		t.Fatalf("Biome config was not deployed to %s; files under isolated home: %v; mise output: %v", filepath.ToSlash(strings.TrimPrefix(biome, home+string(os.PathSeparator))), deployed, biomeOutput)
	}
	var config struct {
		Formatter struct {
			IndentWidth int `json:"indentWidth"`
		} `json:"formatter"`
	}
	if err := json.Unmarshal(read(t, biome), &config); err != nil {
		t.Fatal(err)
	}
	if config.Formatter.IndentWidth != 2 {
		t.Fatal("unexpected indent width")
	}
	if _, err := os.Stat(filepath.Join(home, ".config/alloy")); !os.IsNotExist(err) {
		t.Fatalf("Alloy configuration should not be deployed: %v", err)
	}
	for _, retired := range []string{".config/ghostty", ".config/alacritty", ".tmux.conf"} {
		if _, err := os.Stat(filepath.Join(home, retired)); !os.IsNotExist(err) {
			t.Fatalf("retired configuration %s should not be deployed: %v", retired, err)
		}
	}
	rexConfigTarget := filepath.Join(home, ".config/rex/init.lua")
	if runtime.GOOS == "windows" {
		rexConfigTarget = filepath.Join(home, "AppData/Roaming/rex/init.lua")
	}
	if !bytes.Equal(read(t, rexConfigTarget), read(t, filepath.Join(root, "home/.config/rex/init.lua"))) {
		t.Fatalf("Rex config at %s does not match source", rexConfigTarget)
	}
	rexKeepAwakeTarget := filepath.Join(home, ".config/rex/keepawake.sh")
	if runtime.GOOS == "darwin" {
		if !bytes.Equal(read(t, rexKeepAwakeTarget), read(t, filepath.Join(root, "home/.config/rex/keepawake.sh"))) {
			t.Fatalf("Rex keep-awake script at %s does not match source", rexKeepAwakeTarget)
		}
	} else if _, err := os.Stat(rexKeepAwakeTarget); !os.IsNotExist(err) {
		t.Fatalf("Rex keep-awake script should not be deployed on %s: %v", runtime.GOOS, err)
	}
	antigravityTitleUnixTarget := filepath.Join(home, ".gemini/antigravity-cli/title.sh")
	antigravityTitleWindowsTarget := filepath.Join(home, ".gemini/antigravity-cli/title.ps1")
	if runtime.GOOS == "windows" {
		if !bytes.Equal(read(t, antigravityTitleWindowsTarget), read(t, filepath.Join(root, "home/.gemini/antigravity-cli/title.ps1"))) {
			t.Fatalf("Antigravity Windows title script at %s does not match source", antigravityTitleWindowsTarget)
		}
		if _, err := os.Stat(antigravityTitleUnixTarget); !os.IsNotExist(err) {
			t.Fatalf("Antigravity Unix title script should not be deployed on windows: %v", err)
		}
	} else {
		if !bytes.Equal(read(t, antigravityTitleUnixTarget), read(t, filepath.Join(root, "home/.gemini/antigravity-cli/title.sh"))) {
			t.Fatalf("Antigravity title script at %s does not match source", antigravityTitleUnixTarget)
		}
		if _, err := os.Stat(antigravityTitleWindowsTarget); !os.IsNotExist(err) {
			t.Fatalf("Antigravity Windows title script should not be deployed on %s: %v", runtime.GOOS, err)
		}
	}
	antigravitySettingsTarget := filepath.Join(home, ".gemini/antigravity-cli/settings.json")
	var antigravitySettings struct {
		Title struct {
			Type    string `json:"type"`
			Command string `json:"command"`
		} `json:"title"`
	}
	if err := json.Unmarshal(read(t, antigravitySettingsTarget), &antigravitySettings); err != nil {
		t.Fatalf("parse %s: %v", antigravitySettingsTarget, err)
	}
	wantTitleCommand := "~/.gemini/antigravity-cli/title.sh"
	if runtime.GOOS == "windows" {
		wantTitleCommand = `powershell -NoProfile -ExecutionPolicy Bypass -File "%USERPROFILE%\.gemini\antigravity-cli\title.ps1"`
	}
	if antigravitySettings.Title.Type != "command" || antigravitySettings.Title.Command != wantTitleCommand {
		t.Fatalf("antigravity settings title = %+v, want type=command command=%q", antigravitySettings.Title, wantTitleCommand)
	}
	sharedInstructions := read(t, filepath.Join(root, "home/.agents/AGENTS.md"))
	lowerInstructions := strings.ToLower(string(sharedInstructions))
	for _, forbidden := range []string{"codex", "antigravity"} {
		if strings.Contains(lowerInstructions, forbidden) {
			t.Fatalf("shared user-wide instructions must not contain agent-specific term %q", forbidden)
		}
	}
	for _, target := range []string{".codex/AGENTS.md", ".gemini/config/AGENTS.md"} {
		deployed := read(t, filepath.Join(home, target))
		if !bytes.Equal(deployed, sharedInstructions) {
			t.Fatalf("%s does not match shared user-wide instructions", target)
		}
	}
	const syncSkill = ".agents/skills/sync-agents-md/SKILL.md"
	sharedSkill := read(t, filepath.Join(root, "home", syncSkill))
	for _, target := range []string{syncSkill, ".gemini/config/skills/sync-agents-md/SKILL.md"} {
		t.Run("deploy/"+target, func(t *testing.T) {
			if !bytes.Equal(read(t, filepath.Join(home, target)), sharedSkill) {
				t.Fatalf("%s does not match the shared skill", target)
			}
		})
	}
	const elementalScript = ".agents/scripts/elemental.py"
	wantElemental := read(t, filepath.Join(root, "home", elementalScript))
	t.Run("deploy/"+elementalScript, func(t *testing.T) {
		if !bytes.Equal(read(t, filepath.Join(home, elementalScript)), wantElemental) {
			t.Fatalf("%s does not match source script", elementalScript)
		}
	})
	for _, retiredSkill := range []string{".agents/skills/github-review-responder", ".agents/skills/review-preflight"} {
		if _, err := os.Stat(filepath.Join(home, retiredSkill)); !os.IsNotExist(err) {
			t.Fatalf("retired skill %s should not be deployed: %v", retiredSkill, err)
		}
	}
	if runtime.GOOS != "windows" {
		contains(t, filepath.Join(home, ".gitconfig"), "~/.config/git/config")
	}
	before := map[string][]byte{}
	err := filepath.WalkDir(home, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "state" || d.Name() == "cache") {
			return filepath.SkipDir
		}
		if !d.IsDir() {
			before[path] = read(t, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	command(t, root, env, "mise", "dot", "apply")
	for path, want := range before {
		rel, err := filepath.Rel(home, path)
		if err != nil {
			t.Fatal(err)
		}
		t.Run("repeat_apply/"+filepath.ToSlash(rel), func(t *testing.T) {
			if !bytes.Equal(read(t, path), want) {
				t.Fatalf("repeat apply changed %s", filepath.Base(path))
			}
		})
	}
	command(t, root, env, "mise", "tasks", "ls")
	command(t, root, env, "mise", "bootstrap", "repos", "apply", "--dry-run")
	command(t, root, env, "mise", "bootstrap", "packages", "status")
}
func TestLocalValuesSurviveApply(t *testing.T) {
	root := repository(t)
	env := isolated(t)
	home := homeOf(env)
	checkout := filepath.Join(home, "checkout")
	if err := os.Mkdir(checkout, 0755); err != nil {
		t.Fatal(err)
	}
	copyTree(t, filepath.Join(root, "home"), filepath.Join(checkout, "home"))
	local := filepath.Join(checkout, "mise.local.toml")
	isolatedMiseConfig(t, filepath.Join(root, "mise.toml"), filepath.Join(checkout, "mise.toml"), home)
	if err := os.WriteFile(local, []byte("# Machine secrets remain local\n[vars]\nemail = \"keep@example.com\"\nghq_root = \"C:/old\"\n[env]\nKEEP_SETTING = \"yes\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	env = append(env, "MISE_TRUSTED_CONFIG_PATHS="+checkout+string(os.PathListSeparator)+home)
	command(t, checkout, env, "mise", "config", "set", "--file", local, "--type", "string", "vars.ghq_root", "D:/source repos")
	for _, tc := range []struct{ name, value string }{
		{name: "email", value: "keep@example.com"},
		{name: "environment", value: "KEEP_SETTING = \"yes\""},
		{name: "comment", value: "# Machine secrets remain local"},
	} {
		t.Run("preserves_"+tc.name, func(t *testing.T) {
			contains(t, local, tc.value)
		})
	}
	for _, step := range []string{"first_apply", "repeat_apply"} {
		t.Run(step, func(t *testing.T) {
			command(t, checkout, env, "mise", "dot", "apply")
			if runtime.GOOS != "windows" {
				contains(t, filepath.Join(home, ".config/git/config"), "D:/source repos")
			}
		})
	}
}
func TestAntigravitySettingsMergePreservesLocalOverrides(t *testing.T) {
	root := repository(t)
	wantCommand := "~/.gemini/antigravity-cli/title.sh"
	if runtime.GOOS == "windows" {
		wantCommand = `powershell -NoProfile -ExecutionPolicy Bypass -File "%USERPROFILE%\.gemini\antigravity-cli\title.ps1"`
	}

	setupCase := func(t *testing.T, initial string) (string, []string, string) {
		t.Helper()
		env := isolated(t)
		home := homeOf(env)
		checkout := filepath.Join(home, "checkout")
		if err := os.Mkdir(checkout, 0755); err != nil {
			t.Fatal(err)
		}
		copyTree(t, filepath.Join(root, "home"), filepath.Join(checkout, "home"))
		isolatedMiseConfig(t, filepath.Join(root, "mise.toml"), filepath.Join(checkout, "mise.toml"), home)
		settingsPath := filepath.Join(home, ".gemini/antigravity-cli/settings.json")
		if err := os.MkdirAll(filepath.Dir(settingsPath), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(settingsPath, []byte(initial), 0600); err != nil {
			t.Fatal(err)
		}
		env = append(env, "MISE_TRUSTED_CONFIG_PATHS="+checkout+string(os.PathListSeparator)+home)
		return checkout, env, settingsPath
	}

	t.Run("adds missing title while preserving existing keys", func(t *testing.T) {
		checkout, env, settingsPath := setupCase(t, `{"model":"keep-me","permissions":{"allow":["read"]}}`+"\n")
		command(t, checkout, env, "mise", "dot", "apply")
		var got struct {
			Model       string `json:"model"`
			Permissions struct {
				Allow []string `json:"allow"`
			} `json:"permissions"`
			Title struct {
				Type    string `json:"type"`
				Command string `json:"command"`
			} `json:"title"`
		}
		if err := json.Unmarshal(read(t, settingsPath), &got); err != nil {
			t.Fatal(err)
		}
		if got.Model != "keep-me" || len(got.Permissions.Allow) != 1 || got.Permissions.Allow[0] != "read" {
			t.Fatalf("existing settings lost: %+v", got)
		}
		if got.Title.Type != "command" || got.Title.Command != wantCommand {
			t.Fatalf("title = %+v, want type=command command=%q", got.Title, wantCommand)
		}
	})

	t.Run("preserves disabled title override", func(t *testing.T) {
		checkout, env, settingsPath := setupCase(t, `{"model":"keep-me","title":{"type":"command","command":"~/.gemini/antigravity-cli/title.sh","enabled":false}}`+"\n")
		command(t, checkout, env, "mise", "dot", "apply")
		var got struct {
			Model string `json:"model"`
			Title struct {
				Enabled *bool  `json:"enabled"`
				Command string `json:"command"`
			} `json:"title"`
		}
		if err := json.Unmarshal(read(t, settingsPath), &got); err != nil {
			t.Fatal(err)
		}
		if got.Model != "keep-me" || got.Title.Enabled == nil || *got.Title.Enabled {
			t.Fatalf("expected title.enabled=false to be preserved, got %+v", got)
		}
	})

	t.Run("preserves custom title command", func(t *testing.T) {
		checkout, env, settingsPath := setupCase(t, `{"model":"keep-me","title":{"type":"command","command":"~/custom.sh"}}`+"\n")
		command(t, checkout, env, "mise", "dot", "apply")
		var got struct {
			Model string `json:"model"`
			Title struct {
				Command string `json:"command"`
			} `json:"title"`
		}
		if err := json.Unmarshal(read(t, settingsPath), &got); err != nil {
			t.Fatal(err)
		}
		if got.Model != "keep-me" || got.Title.Command != "~/custom.sh" {
			t.Fatalf("expected custom title command to be preserved, got %+v", got)
		}
	})
}
func TestBiomeConfig(t *testing.T) {
	if _, err := exec.LookPath("biome"); err != nil {
		t.Skip("biome is not installed")
	}
	env := isolated(t)
	home := homeOf(env)
	project := filepath.Join(home, "project")
	if err := os.Mkdir(project, 0755); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(home, ".config/biome")
	if runtime.GOOS == "darwin" {
		dir = filepath.Join(home, "Library/Application Support/biome")
	}
	if runtime.GOOS == "windows" {
		dir = filepath.Join(home, "AppData/Roaming/biome/config")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "biome.json"), read(t, filepath.Join(repository(t), "home/.config/biome/biome.json")), 0600); err != nil {
		t.Fatal(err)
	}
	sample := "const value = {\n  enabled: true,\n};\n"
	format := func() string {
		cmd := exec.Command("biome", "format", "--stdin-file-path=example.js")
		cmd.Dir = project
		cmd.Env = env
		cmd.Stdin = strings.NewReader(sample)
		out, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}
	if format() != sample {
		t.Fatal("shared formatting differs")
	}
	if err := os.WriteFile(filepath.Join(project, "biome.json"), []byte(`{"formatter":{"indentStyle":"tab"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if format() != strings.ReplaceAll(sample, "  enabled", "\tenabled") {
		t.Fatal("project override ignored")
	}
}

func TestRexConfig(t *testing.T) {
	if _, err := exec.LookPath("rex"); err != nil {
		t.Skip("rex is not installed")
	}
	ctx := context.Background()
	initLua := filepath.Join(repository(t), "home/.config/rex/init.lua")
	report, err := dotrex.CheckConfigFile(ctx, initLua, nil)
	if err != nil {
		t.Fatalf("CheckConfigFile(%s) failed: %v", initLua, err)
	}
	if len(report.Diagnostics) != 0 || report.SettingsIncomplete || len(report.ResumeRules) == 0 {
		t.Fatalf("unexpected Rex config check report: %+v", report)
	}

	temp := t.TempDir()
	unknownSetting := filepath.Join(temp, "unknown-setting.lua")
	if err := os.WriteFile(unknownSetting, []byte("rex.set(\"nonexistent.setting\", true)\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := dotrex.CheckConfigFile(ctx, unknownSetting, nil); err == nil {
		t.Fatal("expected unknown rex.set key warning to fail CheckConfigFile")
	}

	typeMismatch := filepath.Join(temp, "type-mismatch.lua")
	if err := os.WriteFile(typeMismatch, []byte("rex.set(\"resume.trust.codex\", 12345)\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := dotrex.CheckConfigFile(ctx, typeMismatch, nil); err == nil {
		t.Fatal("expected rex.set type mismatch to fail CheckConfigFile")
	}
}

func TestPlatformSources(t *testing.T) {
	root := repository(t)
	// Let mise validate and resolve every platform's declared source mapping.
	config := string(read(t, filepath.Join(root, "mise.toml")))
	for _, platform := range []string{"linux", "macos", "windows"} {
		t.Run("platform/"+platform, func(t *testing.T) {
			if !strings.Contains(config, `os = "`+platform+`"`) {
				t.Fatalf("missing platform %s", platform)
			}
		})
	}
	for _, line := range strings.Split(config, "\n") {
		marker := `source = "`
		index := strings.Index(line, marker)
		if index < 0 {
			continue
		}
		source := strings.SplitN(line[index+len(marker):], `"`, 2)[0]
		t.Run("source/"+filepath.ToSlash(source), func(t *testing.T) {
			info, err := os.Stat(filepath.Join(root, source))
			if err != nil || info.IsDir() {
				t.Fatalf("missing declared source %s", source)
			}
		})
	}
	t.Run("windows_preserves_main_git_configuration", func(t *testing.T) {
		gitconfig := strings.SplitN(strings.SplitN(config, "[dotfiles.\"gitconfig\"]", 2)[1], "[dotfiles.biome]", 2)[0]
		if strings.Contains(gitconfig, `os = "windows"`) {
			t.Fatal("Windows main Git configuration must be preserved")
		}
	})
}

func TestGitHubWorkflowAndDependabotConfig(t *testing.T) {
	root := repository(t)
	workflow := string(read(t, filepath.Join(root, ".github/workflows/mise-check.yml")))
	parts := strings.SplitN(workflow, "\n  deploy-pages:\n", 2)
	if len(parts) != 2 {
		t.Fatal("mise-check.yml is missing deploy-pages job")
	}
	beforeDeploy, deployJob := parts[0], parts[1]

	t.Run("workflow/validate_uploads_pages_artifact", func(t *testing.T) {
		for _, want := range []string{
			"pages_artifact_name: github-pages-${{ github.run_attempt }}",
			"actions/upload-pages-artifact@",
			"name: github-pages-${{ github.run_attempt }}",
		} {
			if !strings.Contains(beforeDeploy, want) {
				t.Fatalf("validate job must contain %q", want)
			}
		}
	})

	t.Run("workflow/deploy_pages_deploys_only", func(t *testing.T) {
		for _, forbidden := range []string{
			"actions/upload-pages-artifact@",
			"actions/download-artifact@",
		} {
			if strings.Contains(deployJob, forbidden) {
				t.Fatalf("deploy-pages job must not contain %q", forbidden)
			}
		}
		for _, want := range []string{
			"group: pages",
			"cancel-in-progress: false",
			"artifact_name: ${{ needs.validate.outputs.pages_artifact_name }}",
		} {
			if !strings.Contains(deployJob, want) {
				t.Fatalf("deploy-pages job must contain %q", want)
			}
		}
	})

	t.Run("dependabot/devcontainers_directory", func(t *testing.T) {
		dependabot := string(read(t, filepath.Join(root, ".github/dependabot.yml")))
		if strings.Contains(dependabot, `directory: "/.devcontainer"`) {
			t.Fatal(`dependabot.yml must not set directory: "/.devcontainer" for devcontainers`)
		}
		want := "package-ecosystem: \"devcontainers\"\n    directory: \"/\""
		if !strings.Contains(dependabot, want) {
			t.Fatalf("dependabot.yml must contain %q", want)
		}
	})
}

func TestElementalGovernance(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		python, err = exec.LookPath("python")
		if err != nil {
			t.Skip("python is not installed")
		}
	}
	root := repository(t)
	checker := filepath.Join(root, "home/.agents/scripts/elemental.py")
	cmd := exec.Command(python, checker, "check", root, "--strict")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("elemental.py check --strict failed: %v\n%s", err, out)
	}
}
