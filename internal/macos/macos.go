package macos

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Asset struct {
	Name   string `json:"name"`
	URL    string `json:"browser_download_url"`
	Digest string `json:"digest"`
}

type RunnerOptions struct{ Repository, Name, Labels, RunnerDir string }
type RunnerDependencies struct {
	GOOS, ARCH string
	UID        int
	Lookup     func(string) error
	Run        func(context.Context, string, string, ...string) ([]byte, error)
	Download   func(context.Context, string, string) error
	Extract    func(context.Context, string, string) error
}

func SetupRunner(ctx context.Context, options RunnerOptions, home string, deps RunnerDependencies, output io.Writer) error {
	if deps.GOOS != "darwin" {
		return fmt.Errorf("runner setup is only supported on macOS")
	}
	if deps.UID == 0 {
		return fmt.Errorf("do not configure a GitHub Actions runner as root")
	}
	arch := deps.ARCH
	switch arch {
	case "x86_64", "amd64":
		arch = "x64"
	case "arm64":
	default:
		return fmt.Errorf("unsupported architecture: %s", deps.ARCH)
	}
	owner, repo, ok := strings.Cut(options.Repository, "/")
	if !ok || owner == "" || repo == "" || strings.Contains(repo, "/") {
		return fmt.Errorf("repository must be OWNER/PRIVATE_REPOSITORY")
	}
	if options.RunnerDir == "" {
		options.RunnerDir = os.Getenv("ACTIONS_RUNNER_DIR")
	}
	if options.RunnerDir == "" {
		options.RunnerDir = filepath.Join(home, "actions-runner")
	}
	if options.Name == "" {
		if name, err := deps.Run(ctx, "", "scutil", "--get", "LocalHostName"); err == nil && strings.TrimSpace(string(name)) != "" {
			options.Name = strings.TrimSpace(string(name))
		} else if name, err := deps.Run(ctx, "", "hostname", "-s"); err == nil {
			options.Name = strings.TrimSpace(string(name))
		}
	}
	if options.Name == "" {
		return fmt.Errorf("could not determine runner name")
	}
	if options.Labels == "" {
		options.Labels = "macos,ai-development"
	}
	if err := deps.Lookup("gh"); err != nil {
		return fmt.Errorf("GitHub CLI is required")
	}
	if _, err := deps.Run(ctx, "", "gh", "auth", "status"); err != nil {
		return fmt.Errorf("authenticate GitHub CLI with gh auth login first")
	}
	visibility, err := deps.Run(ctx, "", "gh", "repo", "view", options.Repository, "--json", "visibility", "--jq", ".visibility")
	if err != nil || strings.TrimSpace(string(visibility)) != "PRIVATE" {
		return fmt.Errorf("%s is not a private repository", options.Repository)
	}
	if _, err := os.Stat(filepath.Join(options.RunnerDir, ".runner")); err == nil {
		fmt.Fprintf(output, "A runner is already configured in %s.\n", options.RunnerDir)
		status, err := deps.Run(ctx, options.RunnerDir, "./svc.sh", "status")
		if len(status) > 0 {
			_, _ = output.Write(status)
		}
		return err
	}
	if entries, err := os.ReadDir(options.RunnerDir); err == nil && len(entries) > 0 {
		return fmt.Errorf("runner directory is not empty; choose another ACTIONS_RUNNER_DIR")
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}
	data, err := deps.Run(ctx, "", "gh", "api", "repos/actions/runner/releases/latest")
	if err != nil {
		return fmt.Errorf("could not read the latest runner release")
	}
	var release struct {
		Tag    string  `json:"tag_name"`
		Assets []Asset `json:"assets"`
	}
	if err := json.Unmarshal(data, &release); err != nil {
		return fmt.Errorf("invalid runner release metadata: %w", err)
	}
	asset, err := SelectRunnerAsset(release.Tag, arch, release.Assets)
	if err != nil {
		return err
	}
	temp, err := os.MkdirTemp("", "dotfiles-runner-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	archive := filepath.Join(temp, "actions-runner.tar.gz")
	if err := deps.Download(ctx, asset.URL, archive); err != nil {
		return fmt.Errorf("could not download runner archive: %w", err)
	}
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	verifyErr := VerifyArchive(f, asset.SHA256)
	closeErr := f.Close()
	if verifyErr != nil {
		return verifyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.MkdirAll(options.RunnerDir, 0o755); err != nil {
		return err
	}
	if err := deps.Extract(ctx, archive, options.RunnerDir); err != nil {
		return fmt.Errorf("could not extract verified runner archive: %w", err)
	}
	tokenData, err := deps.Run(ctx, "", "gh", "api", "--method", "POST", fmt.Sprintf("repos/%s/actions/runners/registration-token", options.Repository), "--jq", ".token")
	if err != nil {
		return fmt.Errorf("could not obtain runner registration token")
	}
	token := strings.TrimSpace(string(tokenData))
	if token == "" {
		return fmt.Errorf("GitHub returned an empty runner registration token")
	}
	configArgs := []string{"./config.sh", "--unattended", "--url", "https://github.com/" + options.Repository, "--token", token, "--name", options.Name, "--labels", options.Labels, "--work", "_work"}
	_, configErr := deps.Run(ctx, options.RunnerDir, configArgs[0], configArgs[1:]...)
	token = ""
	if configErr != nil {
		return fmt.Errorf("runner configuration failed")
	}
	for _, args := range [][]string{{"./svc.sh", "install"}, {"./svc.sh", "start"}, {"./svc.sh", "status"}} {
		if _, err := deps.Run(ctx, options.RunnerDir, args[0], args[1:]...); err != nil {
			return fmt.Errorf("runner service command %s failed: %w", args[1], err)
		}
	}
	fmt.Fprintf(output, "GitHub Actions runner %s is registered for %s.\n", options.Name, options.Repository)
	return nil
}

func DownloadArchive(ctx context.Context, url, destination string) error {
	client := &http.Client{Timeout: 5 * time.Minute}
	var last error
	for attempt := 0; attempt < 3; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		response, err := client.Do(req)
		if err != nil {
			last = err
			continue
		}
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			response.Body.Close()
			last = fmt.Errorf("download returned HTTP %s", response.Status)
			continue
		}
		file, err := os.OpenFile(destination, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
		if err != nil {
			response.Body.Close()
			return err
		}
		_, copyErr := io.Copy(file, response.Body)
		bodyErr := response.Body.Close()
		closeErr := file.Close()
		if copyErr != nil {
			return copyErr
		}
		if bodyErr != nil {
			return bodyErr
		}
		if closeErr != nil {
			return closeErr
		}
		return nil
	}
	return last
}

func ExtractRunner(ctx context.Context, archive, destination string) error {
	cmd := exec.CommandContext(ctx, "tar", "-xzf", archive, "-C", destination)
	return cmd.Run()
}

type RunnerAsset struct{ Version, Name, URL, SHA256 string }

func SelectRunnerAsset(tag, arch string, assets []Asset) (RunnerAsset, error) {
	version := strings.TrimPrefix(tag, "v")
	if version == "" || (arch != "x64" && arch != "arm64") {
		return RunnerAsset{}, fmt.Errorf("invalid runner release metadata")
	}
	name := fmt.Sprintf("actions-runner-osx-%s-%s.tar.gz", arch, version)
	for _, asset := range assets {
		if asset.Name != name {
			continue
		}
		if asset.URL == "" || !strings.HasPrefix(asset.Digest, "sha256:") {
			return RunnerAsset{}, fmt.Errorf("runner asset is missing its URL or SHA-256 digest")
		}
		digest := strings.TrimPrefix(asset.Digest, "sha256:")
		decoded, err := hex.DecodeString(digest)
		if err != nil || len(decoded) != sha256.Size {
			return RunnerAsset{}, fmt.Errorf("runner asset has an invalid SHA-256 digest")
		}
		return RunnerAsset{Version: version, Name: name, URL: asset.URL, SHA256: strings.ToLower(digest)}, nil
	}
	return RunnerAsset{}, fmt.Errorf("runner release asset %s was not found", name)
}

func VerifyArchive(archive io.Reader, expectedSHA256 string) error {
	expected, err := hex.DecodeString(expectedSHA256)
	if err != nil || len(expected) != sha256.Size {
		return fmt.Errorf("invalid expected SHA-256 digest")
	}
	hash := sha256.New()
	if _, err := io.Copy(hash, archive); err != nil {
		return err
	}
	if !strings.EqualFold(hex.EncodeToString(hash.Sum(nil)), expectedSHA256) {
		return fmt.Errorf("runner archive checksum verification failed")
	}
	return nil
}
