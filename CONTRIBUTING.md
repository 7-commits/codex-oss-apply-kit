# Contributing

Contributions should make the application draft more truthful, easier to verify, or easier to maintain.

## Local checks

```powershell
go test -race -shuffle=on -count=1 ./...
go run ./cmd/codex-oss-apply-kit --manifest examples/new-project.json
```

## Pull requests

- Keep changes small and behavior-focused.
- Add or update tests for every behavior change.
- Do not add network calls unless they are optional and tested behind a deterministic fake.
- Do not add functionality that helps users fabricate maintainership, usage metrics, or contribution history.
