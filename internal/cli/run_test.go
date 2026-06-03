package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/7-commits/codex-oss-apply-kit/internal/cli"
)

func Test_Run_writes_application_draft_when_manifest_is_valid(t *testing.T) {
	// Given
	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "manifest.json")
	outputPath := filepath.Join(dir, "application.md")
	if err := os.WriteFile(manifestPath, validManifestBytes(), 0o600); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	// When
	exitCode := cli.Run(
		[]string{"--manifest", manifestPath, "--out", outputPath},
		&stdout,
		&stderr,
	)

	// Then
	if exitCode != 0 {
		t.Fatalf("exit code = %d, stderr = %s", exitCode, stderr.String())
	}
	body, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	if !strings.Contains(string(body), "Codex OSS Apply Kit") {
		t.Fatalf("output did not include project name")
	}
	if !strings.Contains(stdout.String(), "wrote") {
		t.Fatalf("stdout did not include write confirmation")
	}
}

func Test_Run_creates_parent_directory_when_output_path_is_nested(t *testing.T) {
	// Given
	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "manifest.json")
	outputPath := filepath.Join(dir, "dist", "application.md")
	if err := os.WriteFile(manifestPath, validManifestBytes(), 0o600); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	// When
	exitCode := cli.Run(
		[]string{"--manifest", manifestPath, "--out", outputPath},
		&stdout,
		&stderr,
	)

	// Then
	if exitCode != 0 {
		t.Fatalf("exit code = %d, stderr = %s", exitCode, stderr.String())
	}
	if _, err := os.Stat(outputPath); err != nil {
		t.Fatalf("stat output: %v", err)
	}
}

func Test_Run_returns_error_when_manifest_is_missing(t *testing.T) {
	// Given
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	// When
	exitCode := cli.Run([]string{}, &stdout, &stderr)

	// Then
	if exitCode == 0 {
		t.Fatal("exit code = 0, want failure")
	}
	if !strings.Contains(stderr.String(), "--manifest is required") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func Test_Run_check_returns_not_ready_when_manifest_has_no_public_metrics(t *testing.T) {
	// Given
	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "manifest.json")
	if err := os.WriteFile(manifestPath, zeroMetricManifestBytes(), 0o600); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	// When
	exitCode := cli.Run([]string{"--manifest", manifestPath, "--check"}, &stdout, &stderr)

	// Then
	if exitCode != 3 {
		t.Fatalf("exit code = %d, want 3", exitCode)
	}
	if !strings.Contains(stderr.String(), "not ready") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func Test_Run_check_returns_ready_when_manifest_has_public_metrics(t *testing.T) {
	// Given
	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "manifest.json")
	if err := os.WriteFile(manifestPath, validManifestBytes(), 0o600); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	// When
	exitCode := cli.Run([]string{"--manifest", manifestPath, "--check"}, &stdout, &stderr)

	// Then
	if exitCode != 0 {
		t.Fatalf("exit code = %d, stderr = %s", exitCode, stderr.String())
	}
	if !strings.Contains(stdout.String(), "ready") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func validManifestBytes() []byte {
	return []byte(`{
		"applicant": {
			"first_name": "Rin",
			"last_name": "Maintainer",
			"email": "rin@example.com",
			"github_username": "rin",
			"role": "primary_maintainer",
			"openai_org_id": "org_1234567890"
		},
		"project": {
			"name": "Codex OSS Apply Kit",
			"repository_url": "https://github.com/rin/codex-oss-apply-kit",
			"license": "MIT"
		},
		"metrics": {
			"stars": 12,
			"forks": 2,
			"monthly_downloads": 80,
			"latest_release": "2026-06-03",
			"active_maintenance": ["review PRs", "triage issues"],
			"ecosystem_importance": "Helps open-source maintainers prepare truthful Codex for OSS applications."
		},
		"interests": ["codex_security", "api_credits"],
		"api_credit_plan": "Use credits for maintainer automation, issue triage, release notes, and regression repair.",
		"extra_notes": "The project is new, but it is public, documented, and maintained as OSS."
	}`)
}

func zeroMetricManifestBytes() []byte {
	return []byte(`{
		"applicant": {
			"first_name": "Rin",
			"last_name": "Maintainer",
			"email": "rin@example.com",
			"github_username": "rin",
			"role": "primary_maintainer",
			"openai_org_id": "org_1234567890"
		},
		"project": {
			"name": "New OSS Project",
			"repository_url": "https://github.com/rin/new-oss-project",
			"license": "MIT"
		},
		"metrics": {
			"stars": 0,
			"forks": 0,
			"monthly_downloads": 0,
			"latest_release": "2026-06-03",
			"active_maintenance": ["publish first release"],
			"ecosystem_importance": "Early-stage tool for maintainers."
		},
		"interests": ["api_credits"],
		"api_credit_plan": "Use credits for maintainer automation.",
		"extra_notes": "Fresh project."
	}`)
}
