package cmd

import (
	"fmt"
	"certpilot/src/config"
	"certpilot/src/internal"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var domainRemoveCmd = &cobra.Command{
	Use:   "remove <domain>",
	Short: "Remove a common name",
	Args:  cobra.ExactArgs(1),
	Run:   runDomainRemove,
}

func runDomainRemove(cmd *cobra.Command, args []string) {
	_, _, cnFile, err := config.InitPaths()
	if err != nil {
		fmt.Printf("Error initializing paths: %v\n", err)
		return
	}

	cn := args[0]
	commonNames, err := internal.LoadCommonNames(cnFile)
	if err != nil {
		fmt.Printf("Error loading common names: %v\n", err)
		return
	}

	found := false
	var newList []string
	for _, name := range commonNames {
		if name == cn {
			found = true
		} else {
			newList = append(newList, name)
		}
	}

	if !found {
		fmt.Printf("Common name '%s' not found.\n", cn)
		return
	}

	content := ""
	if len(newList) > 0 {
		content = strings.Join(newList, "\n") + "\n"
	}
	if err := os.WriteFile(cnFile, []byte(content), 0644); err != nil {
		fmt.Printf("Error updating CN file: %v\n", err)
		return
	}

	fmt.Printf("Removed '%s' from common names list.\n", cn)
}
