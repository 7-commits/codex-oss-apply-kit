package application_test

import (
	"strings"
	"testing"

	"github.com/7-commits/codex-oss-apply-kit/internal/application"
)

func Test_RenderApplicationDraft_keeps_form_fields_under_500_characters(t *testing.T) {
	// Given
	manifest, err := application.ParseManifest(validManifestBytes())
	if err != nil {
		t.Fatalf("ParseManifest returned error: %v", err)
	}

	// When
	draft := application.RenderApplicationDraft(manifest)

	// Then
	for _, field := range draft.FormFields {
		if len(field.Value) > 500 {
			t.Fatalf("%s length = %d, want <= 500", field.Name, len(field.Value))
		}
	}
	if !strings.Contains(draft.Markdown, "Submit only truthful public evidence") {
		t.Fatalf("draft markdown did not include honesty warning")
	}
}

func Test_RenderApplicationDraft_lists_no_instant_eligibility_when_metrics_are_zero(t *testing.T) {
	// Given
	manifest, err := application.ParseManifest([]byte(`{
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
	}`))
	if err != nil {
		t.Fatalf("ParseManifest returned error: %v", err)
	}

	// When
	draft := application.RenderApplicationDraft(manifest)

	// Then
	if !strings.Contains(draft.Markdown, "Not ready for submission yet") {
		t.Fatalf("draft did not mark zero-metric project as not ready")
	}
}

func Test_EvaluateReadiness_returns_blocker_when_public_metrics_are_zero(t *testing.T) {
	// Given
	manifest, err := application.ParseManifest([]byte(`{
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
	}`))
	if err != nil {
		t.Fatalf("ParseManifest returned error: %v", err)
	}

	// When
	report := application.EvaluateReadiness(manifest)

	// Then
	if report.Ready {
		t.Fatal("Ready = true, want false")
	}
	if len(report.Blockers) != 1 {
		t.Fatalf("Blockers length = %d, want 1", len(report.Blockers))
	}
}

func Test_EvaluateReadiness_returns_evidence_when_public_metrics_exist(t *testing.T) {
	// Given
	manifest, err := application.ParseManifest(validManifestBytes())
	if err != nil {
		t.Fatalf("ParseManifest returned error: %v", err)
	}

	// When
	report := application.EvaluateReadiness(manifest)

	// Then
	if !report.Ready {
		t.Fatalf("Ready = false, blockers = %v", report.Blockers)
	}
	if len(report.Evidence) == 0 {
		t.Fatal("Evidence is empty")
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
