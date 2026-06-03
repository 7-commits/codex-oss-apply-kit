# Codex OSS Apply Kit

Codex OSS Apply Kit is a small CLI that turns a truthful open-source project evidence manifest into an OpenAI Codex for Open Source application draft.

It is designed for maintainers who want to avoid inflated claims. If the project has no public usage or contribution evidence yet, the generated draft says it is not ready for submission.

## What it does

- Reads a JSON manifest describing a public GitHub repository, maintainer role, project metrics, and API-credit usage plan.
- Validates that identity and repository fields are not empty or malformed.
- Generates form-ready text fields that stay under the 500-character limits.
- Marks fresh zero-metric projects as "Not ready for submission yet" instead of pretending they qualify.

## Quick start

```powershell
go test ./...
go run ./cmd/codex-oss-apply-kit --manifest examples/ready-project.json --check
go run ./cmd/codex-oss-apply-kit --manifest examples/new-project.json --out application.md
```

Open `application.md` and replace every example value with public evidence from your real repository before applying.

`--check` exits with code `3` when a manifest is valid but not ready to submit. `examples/new-project.json` demonstrates that failing path for a fresh repository.

## Manifest format

```json
{
  "applicant": {
    "first_name": "8dgts",
    "last_name": "Maintainer",
    "email": "maintainer@example.com",
    "github_username": "7-commits",
    "role": "primary_maintainer",
    "openai_org_id": "org_replace_me"
  },
  "project": {
    "name": "Codex OSS Apply Kit",
    "repository_url": "https://github.com/7-commits/codex-oss-apply-kit",
    "license": "MIT"
  },
  "metrics": {
    "stars": 0,
    "forks": 0,
    "monthly_downloads": 0,
    "latest_release": "2026-06-03",
    "active_maintenance": ["publish first release"],
    "ecosystem_importance": "Helps maintainers prepare truthful Codex for OSS applications."
  },
  "interests": ["api_credits"],
  "api_credit_plan": "Use credits for maintainer automation, issue triage, release notes, and regression repair.",
  "extra_notes": "Fresh project."
}
```

Valid roles:

- `primary_maintainer`
- `core_contributor`

Valid interests:

- `codex_security`
- `api_credits`

## Honest application rule

Do not submit an application that claims you maintain a repository you do not control. Do not claim usage metrics that are not public. This tool is useful only when the manifest reflects public evidence.

If you are starting from zero, publish the repository first, ship releases, write issues, respond to pull requests, and document real users before applying.

## Development

```powershell
go test -race -shuffle=on -count=1 ./...
go run ./cmd/codex-oss-apply-kit --manifest examples/ready-project.json --check
go run ./cmd/codex-oss-apply-kit --manifest examples/new-project.json
```

Release notes are maintained in `CHANGELOG.md`. The release process is documented in `docs/release-checklist.md`.

## Publishing your first public repository

After replacing the manifest and README examples with your actual GitHub account:

```powershell
git init
git add .
git commit -m "initial public release"
git branch -M main
git remote add origin https://github.com/7-commits/codex-oss-apply-kit.git
git push -u origin main
```

Then create a GitHub release such as `v0.1.0` and keep the issue tracker active.
