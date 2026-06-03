package cmd

import (
	"fmt"
	"certpilot/src/config"
	"certpilot/src/internal"

	"github.com/spf13/cobra"
)

var domainAddCmd = &cobra.Command{
	Use:   "add <domain>",
	Short: "Add a new common name",
	Args:  cobra.ExactArgs(1),
	Run:   runDomainAdd,
}

func runDomainAdd(cmd *cobra.Command, args []string) {
	_, _, cnFile, err := config.InitPaths()
	if err != nil {
		fmt.Printf("Error initializing paths: %v\n", err)
		return
	}

	cn := args[0]
	commonNames, _ := internal.LoadCommonNames(cnFile)
	if contains(commonNames, cn) {
		fmt.Printf("Common name '%s' already exists.\n", cn)
		return
	}

	if err := appendToCNFile(cnFile, cn); err != nil {
		fmt.Printf("Error adding common name: %v\n", err)
		return
	}
	fmt.Printf("Added '%s' to common names list.\n", cn)
}
