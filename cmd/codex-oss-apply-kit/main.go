package main

import (
	"os"

	"github.com/7-commits/codex-oss-apply-kit/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
