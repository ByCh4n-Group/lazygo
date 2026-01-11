package app

import (
	"fmt"

	"github.com/user/lazy_go/pkg/flags"
	"github.com/user/lazy_go/pkg/i18n"
)

// Run starts the application
func Run(cfg *flags.Config) error {
	if cfg.Verbose {
		fmt.Printf("Language: %s\n", i18n.GetLanguage())
		fmt.Printf("Available languages: %v\n", i18n.AvailableLanguages())
	}

	// Welcome message
	fmt.Println(i18n.T("Welcome!"))

	// TODO: Add your main application logic here
	// Example:
	// return runMainLogic(cfg)

	return nil
}
