package rex

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestValidateConfigReport(t *testing.T) {
	t.Run("accepts valid report", func(t *testing.T) {
		raw := []byte(`{
			"path": "/tmp/init.lua",
			"exists": true,
			"bindings": 1,
			"removals": 0,
			"modes": 0,
			"actions": [],
			"settings": [{"key": "resume.trust.claude"}],
			"removed_settings": [],
			"settings_incomplete": false,
			"resume_rules": [{"name": "codex", "built_in": true}],
			"diagnostics": []
		}`)
		report, err := ValidateConfigReport(raw)
		if err != nil {
			t.Fatalf("ValidateConfigReport() unexpected error = %v", err)
		}
		if report.Bindings != 1 || len(report.Settings) != 1 || len(report.ResumeRules) != 1 {
			t.Fatalf("unexpected report fields: %+v", report)
		}
	})

	t.Run("rejects warning diagnostic", func(t *testing.T) {
		raw := []byte(`{
			"exists": true,
			"settings_incomplete": false,
			"diagnostics": [{"severity": "warning", "source": "init.lua:1", "message": "unknown setting"}]
		}`)
		if _, err := ValidateConfigReport(raw); err == nil {
			t.Fatal("expected warning diagnostic to fail validation")
		}
	})

	t.Run("rejects error diagnostic", func(t *testing.T) {
		raw := []byte(`{
			"exists": true,
			"settings_incomplete": false,
			"diagnostics": [{"severity": "error", "source": "init.lua:2", "message": "invalid type"}]
		}`)
		if _, err := ValidateConfigReport(raw); err == nil {
			t.Fatal("expected error diagnostic to fail validation")
		}
	})

	t.Run("rejects incomplete settings", func(t *testing.T) {
		raw := []byte(`{
			"exists": true,
			"settings_incomplete": true,
			"diagnostics": []
		}`)
		if _, err := ValidateConfigReport(raw); err == nil {
			t.Fatal("expected settings_incomplete=true to fail validation")
		}
	})

	t.Run("rejects missing file", func(t *testing.T) {
		raw := []byte(`{
			"exists": false,
			"settings_incomplete": false,
			"diagnostics": []
		}`)
		if _, err := ValidateConfigReport(raw); err == nil {
			t.Fatal("expected exists=false to fail validation")
		}
	})

	t.Run("rejects invalid JSON", func(t *testing.T) {
		if _, err := ValidateConfigReport([]byte("not json")); err == nil {
			t.Fatal("expected invalid JSON to fail validation")
		}
	})
}

func TestCheckConfigFile(t *testing.T) {
	t.Run("passes valid JSON from runner", func(t *testing.T) {
		var gotName string
		var gotArgs []string
		report, err := CheckConfigFile(context.Background(), "/tmp/init.lua", func(_ context.Context, name string, args ...string) ([]byte, error) {
			gotName, gotArgs = name, args
			return []byte(`{"exists":true,"settings_incomplete":false,"resume_rules":[{"name":"claude"}],"diagnostics":[]}`), nil
		})
		if err != nil {
			t.Fatalf("CheckConfigFile() unexpected error = %v", err)
		}
		if gotName != "rex" || !reflect.DeepEqual(gotArgs, []string{"config", "check", "/tmp/init.lua", "--json"}) {
			t.Fatalf("command = %q %v", gotName, gotArgs)
		}
		if len(report.ResumeRules) != 1 {
			t.Fatalf("ResumeRules = %+v, want 1", report.ResumeRules)
		}
	})

	t.Run("rejects non-zero exit status even with trailing error text", func(t *testing.T) {
		_, err := CheckConfigFile(context.Background(), "/tmp/bad.lua", func(_ context.Context, _ string, _ ...string) ([]byte, error) {
			return []byte(`{"exists":true,"settings_incomplete":false,"diagnostics":[{"severity":"error","source":"bad.lua:1","message":"bad key"}]}` + "\nError: the configuration has errors\n"), errors.New("exit status 1")
		})
		if err == nil {
			t.Fatal("expected error for non-zero exit status")
		}
		if !strings.Contains(err.Error(), "bad key") {
			t.Fatalf("expected diagnostic detail in error, got %v", err)
		}
	})

	t.Run("rejects non-zero exit status without JSON", func(t *testing.T) {
		_, err := CheckConfigFile(context.Background(), "/tmp/missing.lua", func(_ context.Context, _ string, _ ...string) ([]byte, error) {
			return nil, errors.New("command failed")
		})
		if err == nil {
			t.Fatal("expected error when command fails")
		}
	})
}
