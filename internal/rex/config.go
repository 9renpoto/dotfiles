package rex

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// Runner executes a command and returns its output.
type Runner func(context.Context, string, ...string) ([]byte, error)

// Diagnostic describes a warning or error reported by `rex config check --json`.
type Diagnostic struct {
	Severity string `json:"severity"`
	Source   string `json:"source"`
	Message  string `json:"message"`
}

// ConfigReport holds the decoded result from `rex config check --json`.
type ConfigReport struct {
	Path               string            `json:"path"`
	Exists             bool              `json:"exists"`
	Bindings           int               `json:"bindings"`
	Removals           int               `json:"removals"`
	Modes              int               `json:"modes"`
	Actions            []json.RawMessage `json:"actions"`
	Settings           []json.RawMessage `json:"settings"`
	RemovedSettings    []json.RawMessage `json:"removed_settings"`
	SettingsIncomplete bool              `json:"settings_incomplete"`
	ResumeRules        []json.RawMessage `json:"resume_rules"`
	ResumeRulesOmitted []json.RawMessage `json:"resume_rules_omitted"`
	Diagnostics        []Diagnostic      `json:"diagnostics"`
}

// ValidateConfigReport decodes the leading JSON report from `rex config check --json`
// and fails on missing files, incomplete settings, or any warning/error diagnostic.
func ValidateConfigReport(data []byte) (ConfigReport, error) {
	var report ConfigReport
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&report); err != nil {
		return ConfigReport{}, fmt.Errorf("parse rex config check output: %w", err)
	}
	if !report.Exists {
		return report, fmt.Errorf("rex config file does not exist: %s", report.Path)
	}
	if report.SettingsIncomplete {
		return report, fmt.Errorf("rex config settings are incomplete")
	}
	if len(report.Diagnostics) > 0 {
		parts := make([]string, 0, len(report.Diagnostics))
		for _, diag := range report.Diagnostics {
			parts = append(parts, fmt.Sprintf("%s (%s): %s", diag.Severity, diag.Source, diag.Message))
		}
		return report, fmt.Errorf("rex config diagnostics: %s", strings.Join(parts, "; "))
	}
	return report, nil
}

// CheckConfigFile runs `rex config check <path> --json` and validates the report.
func CheckConfigFile(ctx context.Context, path string, run Runner) (ConfigReport, error) {
	if run == nil {
		run = func(ctx context.Context, name string, args ...string) ([]byte, error) {
			return exec.CommandContext(ctx, name, args...).CombinedOutput()
		}
	}
	out, cmdErr := run(ctx, "rex", "config", "check", path, "--json")
	report, reportErr := ValidateConfigReport(out)
	if reportErr != nil {
		if cmdErr != nil {
			return report, fmt.Errorf("%w (%v)", reportErr, cmdErr)
		}
		return report, reportErr
	}
	if cmdErr != nil {
		return report, fmt.Errorf("rex config check failed: %w", cmdErr)
	}
	return report, nil
}
