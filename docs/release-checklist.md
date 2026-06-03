# Release Checklist

Use this checklist before publishing a public tag.

## Preflight

- Run `go test -shuffle=on -count=1 ./...`.
- Build the CLI binary.
- Run `codex-oss-apply-kit --manifest examples/ready-project.json --check`.
- Confirm `codex-oss-apply-kit --manifest examples/new-project.json --check` exits with code `3`.
- Update `CHANGELOG.md`.

## Tagging

```powershell
git tag -a v0.1.0 -m "v0.1.0"
git push origin main --tags
```

## After Release

- Confirm GitHub Actions passes on the pushed tag or main branch.
- Open public issues for the next concrete improvements.
- Keep all application examples marked as examples unless they describe a real repository.
