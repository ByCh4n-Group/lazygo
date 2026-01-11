package flags

import (
	"flag"
	"fmt"
	"os"
	"runtime"

	"github.com/user/lazy_go/pkg/i18n"
)

// Config holds the application configuration
type Config struct {
	// General flags
	Language    string
	ShowHelp    bool
	ShowVersion bool
	Verbose     bool

	// Application specific flags can be added here
	// ConfigPath string
	// Debug      bool
}

// Version information
var (
	version   = "dev"
	buildDate = "unknown"
	gitCommit = "unknown"
)

// SetVersionInfo sets version info (called from main)
func SetVersionInfo(v, date, commit string) {
	version = v
	buildDate = date
	gitCommit = commit
}

// Parse parses command line arguments
func Parse() *Config {
	cfg := &Config{}

	// Language flag - parse first to show other messages in correct language
	flag.StringVar(&cfg.Language, "lang", "", i18n.T("Set language (en, tr)"))
	flag.StringVar(&cfg.Language, "l", "", i18n.T("Set language (en, tr)")+" (short)")

	// Help flag
	flag.BoolVar(&cfg.ShowHelp, "help", false, i18n.T("Show this help message"))
	flag.BoolVar(&cfg.ShowHelp, "h", false, i18n.T("Show this help message")+" (short)")

	// Version flag
	flag.BoolVar(&cfg.ShowVersion, "version", false, i18n.T("Show version information"))
	flag.BoolVar(&cfg.ShowVersion, "v", false, i18n.T("Show version information")+" (short)")

	// Verbose flag
	flag.BoolVar(&cfg.Verbose, "verbose", false, i18n.T("Enable verbose output"))

	// Custom usage function
	flag.Usage = func() {
		PrintHelp()
	}

	flag.Parse()

	// Update i18n if language was specified
	if cfg.Language != "" {
		i18n.SetLanguage(cfg.Language)
	}

	return cfg
}

// PrintHelp prints the help message
func PrintHelp() {
	appName := os.Args[0]
	fmt.Printf("\n%s - %s\n\n", appName, i18n.T("A simple and efficient CLI tool"))
	fmt.Printf("%s:\n", i18n.T("Usage"))
	fmt.Printf("  %s [options]\n\n", appName)
	fmt.Printf("%s:\n", i18n.T("Options"))
	fmt.Printf("  -h, --help        %s\n", i18n.T("Show this help message"))
	fmt.Printf("  -v, --version     %s\n", i18n.T("Show version information"))
	fmt.Printf("  -l, --lang        %s\n", i18n.T("Set language (en, tr)"))
	fmt.Printf("      --verbose     %s\n", i18n.T("Enable verbose output"))
	fmt.Printf("\n%s:\n", i18n.T("Examples"))
	fmt.Printf("  %s --help\n", appName)
	fmt.Printf("  %s --lang=tr\n", appName)
	fmt.Println()
}

// PrintVersion prints version information
func PrintVersion() {
	fmt.Printf("%s:\n", i18n.T("Version Information"))
	fmt.Printf("  Version:    %s\n", version)
	fmt.Printf("  Build Date: %s\n", buildDate)
	fmt.Printf("  Git Commit: %s\n", gitCommit)
	fmt.Printf("  Go Version: %s\n", runtime.Version())
	fmt.Printf("  OS/Arch:    %s/%s\n", runtime.GOOS, runtime.GOARCH)
}

// GetVersion returns just the version string
func GetVersion() string {
	return version
}
