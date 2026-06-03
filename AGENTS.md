# Project Notes

- This is a small Go CLI. Keep files under 250 pure LOC.
- Do not add network calls to the default path.
- Do not help users fabricate maintainer status or project metrics.
- Use `go test -race -shuffle=on -count=1 ./...` before reporting completion.
