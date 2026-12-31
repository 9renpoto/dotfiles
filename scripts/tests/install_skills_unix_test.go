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

func initBareFixtureRepo(t *testing.T, baseDir, repo string, files map[string][]byte) {
	t.Helper()
	bare := filepath.Join(baseDir, filepath.FromSlash(repo)+".git")
	work := t.TempDir()
	if err := os.MkdirAll(filepath.Dir(bare), 0o755); err != nil {
		t.Fatal(err)
	}
	runGit := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "init.defaultBranch=main"}, args...)...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
		}
	}
	runGit(baseDir, "init", "--bare", bare)
	runGit(bare, "config", "uploadpack.allowFilter", "true")
	runGit(work, "init")
	for rel, data := range files {
		dest := filepath.Join(work, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dest, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runGit(work, "add", ".")
	runGit(work, "commit", "-m", "fixture")
	runGit(work, "remote", "add", "origin", bare)
	runGit(work, "push", "origin", "main")
	runGit(bare, "symbolic-ref", "HEAD", "refs/heads/main")
}

func setupSkillsFixtures(t *testing.T) string {
	t.Helper()
	reposDir := t.TempDir()
	initBareFixtureRepo(t, reposDir, "frankchu91/elemental-agent-skills", map[string][]byte{
		"skills/design-principles/SKILL.md":  []byte("---\nname: design-principles\n---\n"),
		"skills/empirical-research/SKILL.md": []byte("---\nname: empirical-research\n---\n"),
		"skills/project-goals/SKILL.md":      []byte("---\nname: project-goals\n---\n"),
	})
	initBareFixtureRepo(t, reposDir, "github/awesome-copilot", map[string][]byte{
		"skills/git-commit/SKILL.md":    []byte("---\nname: git-commit\n---\n"),
		"skills/github-issues/SKILL.md": []byte("---\nname: github-issues\n---\n"),
	})
	initBareFixtureRepo(t, reposDir, "github/gh-stack", map[string][]byte{
		"skills/gh-stack/SKILL.md":                   []byte("---\nname: gh-stack\n---\n"),
		"skills/gh-stack/references/stack-design.md": []byte("# Stack design\n"),
	})
	initBareFixtureRepo(t, reposDir, "mattpocock/skills", map[string][]byte{
		"skills/engineering/domain-modeling/SKILL.md": []byte("---\nname: domain-modeling\n---\n"),
		"skills/engineering/grill-with-docs/SKILL.md": []byte("---\nname: grill-with-docs\n---\n"),
		"skills/productivity/grilling/SKILL.md":       []byte("---\nname: grilling\n---\n"),
	})
	return reposDir
}

func TestInstallSkillsUnix(t *testing.T) {
	root := repository(t)
	scriptPath := filepath.Join(root, "scripts/install-skills.sh")
	reposDir := setupSkillsFixtures(t)
	gitBaseURL := "file://" + filepath.ToSlash(reposDir)

	wantElemental := read(t, filepath.Join(root, "home/.agents/scripts/elemental.py"))
	wantSyncSkill := read(t, filepath.Join(root, "home/.agents/skills/sync-agents-md/SKILL.md"))
	wantAgentsMD := read(t, filepath.Join(root, "home/.agents/AGENTS.md"))

	assertExecutableMatch := func(t *testing.T, path string, want []byte) {
		t.Helper()
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat %s: %v", path, err)
		}
		if info.Mode()&0o111 == 0 {
			t.Fatalf("%s must be executable (mode %v)", path, info.Mode())
		}
		if !bytes.Equal(read(t, path), want) {
			t.Fatalf("%s content does not match source", path)
		}
	}

	t.Run("starter_default_and_idempotent", func(t *testing.T) {
		env := isolated(t)
		home := homeOf(env)
		tmpDir := t.TempDir()
		env = append(env, "TMPDIR="+tmpDir, "DOTFILES_GIT_BASE_URL="+gitBaseURL, "DOTFILES_SKIP_GH_SKILL=1")

		manualSkill := filepath.Join(home, ".agents/skills/manual-skill/SKILL.md")
		if err := os.MkdirAll(filepath.Dir(manualSkill), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(manualSkill, []byte("keep-me\n"), 0o600); err != nil {
			t.Fatal(err)
		}

		for _, runLabel := range []string{"first", "second"} {
			t.Run(runLabel, func(t *testing.T) {
				cmd := exec.Command("/bin/sh", scriptPath)
				cmd.Dir = root
				cmd.Env = env
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("install-skills.sh failed on %s run: %v\n%s", runLabel, err, out)
				}
			})
		}

		leftovers, err := filepath.Glob(filepath.Join(tmpDir, "dotfiles-skills.*"))
		if err != nil {
			t.Fatal(err)
		}
		if len(leftovers) != 0 {
			t.Fatalf("temporary directories were not cleaned up: %v", leftovers)
		}

		for _, name := range []string{"design-principles", "empirical-research", "project-goals"} {
			gotSkill := string(read(t, filepath.Join(home, ".agents/skills", name, "SKILL.md")))
			if !strings.Contains(gotSkill, "name: "+name) {
				t.Fatalf("unexpected SKILL.md for %s: %q", name, gotSkill)
			}
			assertExecutableMatch(t, filepath.Join(home, ".agents/skills", name, "scripts/elemental.py"), wantElemental)
		}
		assertExecutableMatch(t, filepath.Join(home, ".agents/scripts/elemental.py"), wantElemental)
		if !bytes.Equal(read(t, filepath.Join(home, ".agents/skills/sync-agents-md/SKILL.md")), wantSyncSkill) {
			t.Fatal("sync-agents-md SKILL.md does not match source")
		}
		if !bytes.Equal(read(t, filepath.Join(home, ".codex/AGENTS.md")), wantAgentsMD) {
			t.Fatal("~/.codex/AGENTS.md does not match source")
		}
		if string(read(t, manualSkill)) != "keep-me\n" {
			t.Fatal("existing non-owned skill was modified")
		}
		for _, absent := range []string{"git-commit", "github-issues", "gh-stack", "domain-modeling", "grill-with-docs", "grilling"} {
			if _, err := os.Stat(filepath.Join(home, ".agents/skills", absent)); !os.IsNotExist(err) {
				t.Fatalf("non-starter skill %s should not be installed: %v", absent, err)
			}
		}
	})

	t.Run("all_installs_every_skillsfile_entry", func(t *testing.T) {
		env := isolated(t)
		home := homeOf(env)
		env = append(env, "DOTFILES_GIT_BASE_URL="+gitBaseURL, "DOTFILES_SKIP_GH_SKILL=1")

		cmd := exec.Command("/bin/sh", scriptPath, "--all")
		cmd.Dir = root
		cmd.Env = env
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("install-skills.sh --all failed: %v\n%s", err, out)
		}

		for _, name := range []string{
			"design-principles",
			"empirical-research",
			"project-goals",
			"git-commit",
			"github-issues",
			"gh-stack",
			"domain-modeling",
			"grill-with-docs",
			"grilling",
			"sync-agents-md",
		} {
			if _, err := os.Stat(filepath.Join(home, ".agents/skills", name, "SKILL.md")); err != nil {
				t.Fatalf("expected skill %s to be installed: %v", name, err)
			}
		}
		if _, err := os.Stat(filepath.Join(home, ".agents/skills/gh-stack/references/stack-design.md")); err != nil {
			t.Fatalf("expected gh-stack reference file: %v", err)
		}
		for _, name := range []string{"design-principles", "empirical-research", "project-goals"} {
			assertExecutableMatch(t, filepath.Join(home, ".agents/skills", name, "scripts/elemental.py"), wantElemental)
		}
		if !bytes.Equal(read(t, filepath.Join(home, ".codex/AGENTS.md")), wantAgentsMD) {
			t.Fatal("~/.codex/AGENTS.md does not match source")
		}
	})

	t.Run("no_agents_md_preserves_existing", func(t *testing.T) {
		env := isolated(t)
		home := homeOf(env)
		env = append(env, "DOTFILES_GIT_BASE_URL="+gitBaseURL, "DOTFILES_SKIP_GH_SKILL=1")

		existingAgents := filepath.Join(home, ".codex/AGENTS.md")
		if err := os.MkdirAll(filepath.Dir(existingAgents), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(existingAgents, []byte("custom-agents\n"), 0o600); err != nil {
			t.Fatal(err)
		}

		cmd := exec.Command("/bin/sh", scriptPath, "--starter", "--no-agents-md")
		cmd.Dir = root
		cmd.Env = env
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("install-skills.sh --starter --no-agents-md failed: %v\n%s", err, out)
		}
		if string(read(t, existingAgents)) != "custom-agents\n" {
			t.Fatal("existing ~/.codex/AGENTS.md was overwritten")
		}
	})

	t.Run("piped_stdin_remote_bootstrap", func(t *testing.T) {
		remoteRepos := t.TempDir()
		initBareFixtureRepo(t, remoteRepos, "frankchu91/elemental-agent-skills", map[string][]byte{
			"skills/design-principles/SKILL.md":  []byte("---\nname: design-principles\n---\n"),
			"skills/empirical-research/SKILL.md": []byte("---\nname: empirical-research\n---\n"),
			"skills/project-goals/SKILL.md":      []byte("---\nname: project-goals\n---\n"),
		})
		initBareFixtureRepo(t, remoteRepos, "9renpoto/dotfiles", map[string][]byte{
			"Skillsfile":                              read(t, filepath.Join(root, "Skillsfile")),
			"home/.agents/AGENTS.md":                  wantAgentsMD,
			"home/.agents/scripts/elemental.py":       wantElemental,
			"home/.agents/skills/sync-agents-md/SKILL.md": wantSyncSkill,
		})

		env := isolated(t)
		home := homeOf(env)
		env = append(env, "DOTFILES_GIT_BASE_URL=file://"+filepath.ToSlash(remoteRepos), "DOTFILES_SKIP_GH_SKILL=1")

		cmd := exec.Command("/bin/sh", "-s", "--", "--starter")
		cmd.Dir = t.TempDir()
		cmd.Env = env
		cmd.Stdin = bytes.NewReader(read(t, scriptPath))
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("piped install-skills.sh failed: %v\n%s", err, out)
		}
		for _, name := range []string{"design-principles", "empirical-research", "project-goals"} {
			if _, err := os.Stat(filepath.Join(home, ".agents/skills", name, "SKILL.md")); err != nil {
				t.Fatalf("expected piped install skill %s: %v", name, err)
			}
			assertExecutableMatch(t, filepath.Join(home, ".agents/skills", name, "scripts/elemental.py"), wantElemental)
		}
		if !bytes.Equal(read(t, filepath.Join(home, ".agents/skills/sync-agents-md/SKILL.md")), wantSyncSkill) {
			t.Fatal("piped sync-agents-md SKILL.md does not match source")
		}
		if !bytes.Equal(read(t, filepath.Join(home, ".codex/AGENTS.md")), wantAgentsMD) {
			t.Fatal("piped ~/.codex/AGENTS.md does not match source")
		}
	})

	t.Run("rejects_unknown_option", func(t *testing.T) {
		cmd := exec.Command("/bin/sh", scriptPath, "--unknown")
		cmd.Env = isolated(t)
		if err := cmd.Run(); err == nil {
			t.Fatal("expected non-zero exit for unknown option")
		}
	})
}
