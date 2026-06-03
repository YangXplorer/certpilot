package cmd

import (
	"fmt"
	"certpilot/src/config"
	"os"
	"regexp"

	"github.com/spf13/cobra"
)

var (
	version = "3.0.0"

	// Command line flags
	cnFlag        string
	emailFlag     string
	countryFlag   string
	stateFlag     string
	localityFlag  string
	orgFlag       string
	orgUnitFlag   string
	outputDirFlag string
	keySizeFlag   int
	noInteractive bool
)

func Execute() error {
	config.InitConfig()
	return rootCmd.Execute()
}

var rootCmd = &cobra.Command{
	Use:     "certpilot",
	Short:   "A powerful CLI tool for managing SSL certificates",
	Version: version,
	Long: `certpilot is a command-line tool that helps you manage SSL certificates.
Generate Certificate Signing Requests (CSRs), manage domains, and deploy
certificates to remote servers via SSH.

Features:
  - Interactive and non-interactive CSR generation
  - SSH-based certificate deployment with backup
  - Domain common name management
  - Web server config validation and auto-reload

Use "certpilot --help" for more information about a command.`,
}

func init() {
	// Add subcommands
	rootCmd.AddCommand(generateCmd)
	rootCmd.AddCommand(configCmd)
	rootCmd.AddCommand(domainCmd)
	rootCmd.AddCommand(deployCmd)

	// Set default command behavior
	rootCmd.CompletionOptions.DisableDefaultCmd = true
}

// Helper functions
func validateEmailFormat(input string) error {
	re := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !re.MatchString(input) {
		return fmt.Errorf("invalid email address format")
	}
	return nil
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func appendToCNFile(cnFile, cn string) error {
	file, err := os.OpenFile(cnFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(cn + "\n")
	return err
}

