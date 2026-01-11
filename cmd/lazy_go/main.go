package main

import (
	"fmt"
	"os"

	"github.com/user/lazy_go/internal/app"
	"github.com/user/lazy_go/pkg/flags"
)

// Version info is set via -ldflags during build
var (
	Version   = "dev"
	BuildDate = "unknown"
	GitCommit = "unknown"
)

func main() {
	// Pass version info to flags package
	flags.SetVersionInfo(Version, BuildDate, GitCommit)

	// Parse flags
	cfg := flags.Parse()

	// Exit if help or version requested
	if cfg.ShowHelp {
		flags.PrintHelp()
		os.Exit(0)
	}

	if cfg.ShowVersion {
		flags.PrintVersion()
		os.Exit(0)
	}

	// Start the application
	if err := app.Run(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
