package application_test

import (
	"errors"
	"testing"

	"github.com/7-commits/codex-oss-apply-kit/internal/application"
)

func Test_ParseManifest_accepts_valid_manifest_when_project_is_public_oss(t *testing.T) {
	// Given
	raw := []byte(`{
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

	// When
	manifest, err := application.ParseManifest(raw)

	// Then
	if err != nil {
		t.Fatalf("ParseManifest returned error: %v", err)
	}
	if manifest.Project.Name.String() != "Codex OSS Apply Kit" {
		t.Fatalf("project name = %q", manifest.Project.Name.String())
	}
}

func Test_ParseManifest_rejects_placeholder_identity_when_user_has_no_github_id(t *testing.T) {
	// Given
	raw := []byte(`{
		"applicant": {
			"first_name": "Rin",
			"last_name": "Maintainer",
			"email": "rin@example.com",
			"github_username": "",
			"role": "primary_maintainer",
			"openai_org_id": "org_1234567890"
		},
		"project": {
			"name": "Codex OSS Apply Kit",
			"repository_url": "https://github.com/rin/codex-oss-apply-kit",
			"license": "MIT"
		},
		"metrics": {
			"stars": 0,
			"forks": 0,
			"monthly_downloads": 0,
			"latest_release": "2026-06-03",
			"active_maintenance": ["review PRs"],
			"ecosystem_importance": "Helps maintainers."
		},
		"interests": ["api_credits"],
		"api_credit_plan": "Use credits for maintainer automation.",
		"extra_notes": ""
	}`)

	// When
	_, err := application.ParseManifest(raw)

	// Then
	if !errors.Is(err, application.ErrInvalidGitHubUsername) {
		t.Fatalf("expected ErrInvalidGitHubUsername, got %v", err)
	}
}

func Test_ParseManifest_accepts_utf8_bom_when_file_was_written_on_windows(t *testing.T) {
	// Given
	raw := append([]byte{0xEF, 0xBB, 0xBF}, []byte(`{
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
			"stars": 1,
			"forks": 0,
			"monthly_downloads": 0,
			"latest_release": "2026-06-03",
			"active_maintenance": ["review PRs"],
			"ecosystem_importance": "Helps maintainers."
		},
		"interests": ["api_credits"],
		"api_credit_plan": "Use credits for maintainer automation.",
		"extra_notes": ""
	}`)...)

	// When
	_, err := application.ParseManifest(raw)

	// Then
	if err != nil {
		t.Fatalf("ParseManifest returned error: %v", err)
	}
}
