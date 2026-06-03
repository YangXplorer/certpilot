package cmd

import (
	"fmt"
	"certpilot/src/config"
	"certpilot/src/internal"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var domainListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all saved common names",
	Run:   runDomainList,
}

func runDomainList(cmd *cobra.Command, args []string) {
	_, _, cnFile, err := config.InitPaths()
	if err != nil {
		fmt.Printf("Error initializing paths: %v\n", err)
		return
	}

	commonNames, err := internal.LoadCommonNames(cnFile)
	if err != nil || len(commonNames) == 0 {
		fmt.Println("No common names found.")
		fmt.Println("Add names using: certpilot domain add <domain>")
		return
	}

	configDir, _, _, _ := config.InitPaths()

	fmt.Printf("Common Names (%d):\n", len(commonNames))
	for i, cn := range commonNames {
		fmt.Printf("  %d. %s\n", i+1, cn)

		safeFileName := internal.SanitizeFileName(cn)
		domainDir := filepath.Join(configDir, safeFileName)

		var files []string
		// Check new format
		if _, err := os.Stat(filepath.Join(domainDir, "key.pem")); err == nil {
			files = append(files, "KEY")
		}
		if _, err := os.Stat(filepath.Join(domainDir, safeFileName+".csr")); err == nil {
			files = append(files, "CSR")
		}
		if _, err := os.Stat(filepath.Join(domainDir, "cert.pem")); err == nil {
			files = append(files, "CRT")
		}
		// Check old format fallback
		if len(files) == 0 {
			if _, err := os.Stat(filepath.Join(domainDir, safeFileName+".key")); err == nil {
				files = append(files, "KEY")
			}
			if _, err := os.Stat(filepath.Join(domainDir, safeFileName+".csr")); err == nil {
				files = append(files, "CSR")
			}
			if _, err := os.Stat(filepath.Join(domainDir, safeFileName+".crt")); err == nil {
				files = append(files, "CRT")
			}
		}

		if len(files) > 0 {
			fmt.Printf("     [%s]\n", strings.Join(files, ", "))
		}
	}
}
