package cmd

import (
	"fmt"
	"certpilot/src/config"
	"certpilot/src/internal"
	"strings"

	"github.com/spf13/cobra"
)

var domainSearchCmd = &cobra.Command{
	Use:   "search <keyword>",
	Short: "Search for common names",
	Args:  cobra.ExactArgs(1),
	Run:   runDomainSearch,
}

func runDomainSearch(cmd *cobra.Command, args []string) {
	_, _, cnFile, err := config.InitPaths()
	if err != nil {
		fmt.Printf("Error initializing paths: %v\n", err)
		return
	}

	keyword := args[0]
	commonNames, err := internal.LoadCommonNames(cnFile)
	if err != nil || len(commonNames) == 0 {
		fmt.Println("No common names found.")
		return
	}

	searchLower := strings.ToLower(keyword)
	var filtered []string
	for _, cn := range commonNames {
		if strings.Contains(strings.ToLower(cn), searchLower) {
			filtered = append(filtered, cn)
		}
	}

	if len(filtered) == 0 {
		fmt.Printf("No common names matching '%s' found.\n", keyword)
		return
	}

	fmt.Printf("Search results for '%s' (%d):\n", keyword, len(filtered))
	for i, cn := range filtered {
		fmt.Printf("  %d. %s\n", i+1, cn)
	}
}
