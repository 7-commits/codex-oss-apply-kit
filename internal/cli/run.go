package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/7-commits/codex-oss-apply-kit/internal/application"
)

const exitNotReady = 3

func Run(args []string, stdout io.Writer, stderr io.Writer) int {
	flags := flag.NewFlagSet("codex-oss-apply-kit", flag.ContinueOnError)
	flags.SetOutput(stderr)
	manifestPath := flags.String("manifest", "", "Path to a project evidence manifest JSON file.")
	outputPath := flags.String("out", "", "Path to write the generated application draft.")
	checkOnly := flags.Bool("check", false, "Exit nonzero when the manifest is not ready for submission.")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *manifestPath == "" {
		_, _ = fmt.Fprintln(stderr, "--manifest is required")
		return 2
	}
	raw, err := os.ReadFile(*manifestPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "read manifest: %v\n", err)
		return 1
	}
	manifest, err := application.ParseManifest(raw)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "parse manifest: %v\n", err)
		return 1
	}
	if *checkOnly {
		return runReadinessCheck(manifest, stdout, stderr)
	}
	draft := application.RenderApplicationDraft(manifest)
	if *outputPath == "" {
		_, _ = fmt.Fprint(stdout, draft.Markdown)
		return 0
	}
	if err := ensureParentDir(*outputPath); err != nil {
		_, _ = fmt.Fprintf(stderr, "create output directory: %v\n", err)
		return 1
	}
	if err := os.WriteFile(*outputPath, []byte(draft.Markdown), 0o600); err != nil {
		_, _ = fmt.Fprintf(stderr, "write output: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "wrote %s\n", *outputPath)
	return 0
}

func runReadinessCheck(manifest application.Manifest, stdout io.Writer, stderr io.Writer) int {
	report := application.EvaluateReadiness(manifest)
	if !report.Ready {
		_, _ = fmt.Fprintf(stderr, "not ready: %s\n", strings.Join(report.Blockers, "; "))
		return exitNotReady
	}
	_, _ = fmt.Fprintf(stdout, "ready: %s\n", strings.Join(report.Evidence, ", "))
	return 0
}

func ensureParentDir(path string) error {
	parent := filepath.Dir(path)
	if parent == "." {
		return nil
	}
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return fmt.Errorf("%s: %w", parent, err)
	}
	return nil
}
