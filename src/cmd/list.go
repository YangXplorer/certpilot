package cmd

import (
	"fmt"
	"mcsr/src/config"
	"mcsr/src/internal"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var (
	addCN    string
	removeCN string
	searchCN string
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List and manage common names",
	Long:  `List all saved common names and manage the CN list.`,
	Run:   runList,
}

func init() {
	listCmd.Flags().StringVarP(&addCN, "add", "a", "", "Add a new common name")
	listCmd.Flags().StringVarP(&removeCN, "remove", "r", "", "Remove a common name")
	listCmd.Flags().StringVarP(&searchCN, "search", "s", "", "Search for common names")
}

func runList(cmd *cobra.Command, args []string) {
	_, _, cnFile, err := config.InitPaths()
	if err != nil {
		fmt.Printf("Error initializing paths: %v\n", err)
		return
	}
	
	// Handle add operation
	if addCN != "" {
		commonNames, _ := internal.LoadCommonNames(cnFile)
		if contains(commonNames, addCN) {
			fmt.Printf("Common name '%s' already exists.\n", addCN)
			return
		}
		
		if err := appendToCNFile(cnFile, addCN); err != nil {
			fmt.Printf("Error adding common name: %v\n", err)
			return
		}
		fmt.Printf("Added '%s' to common names list.\n", addCN)
		return
	}
	
	// Handle remove operation
	if removeCN != "" {
		commonNames, err := internal.LoadCommonNames(cnFile)
		if err != nil {
			fmt.Printf("Error loading common names: %v\n", err)
			return
		}
		
		found := false
		var newList []string
		for _, cn := range commonNames {
			if cn == removeCN {
				found = true
			} else {
				newList = append(newList, cn)
			}
		}
		
		if !found {
			fmt.Printf("Common name '%s' not found.\n", removeCN)
			return
		}
		
		// Write back the updated list
		content := strings.Join(newList, "\n") + "\n"
		if err := os.WriteFile(cnFile, []byte(content), 0644); err != nil {
			fmt.Printf("Error updating CN file: %v\n", err)
			return
		}
		
		fmt.Printf("Removed '%s' from common names list.\n", removeCN)
		return
	}
	
	// Load and display common names
	commonNames, err := internal.LoadCommonNames(cnFile)
	if err != nil || len(commonNames) == 0 {
		fmt.Println("No common names found.")
		fmt.Printf("Add names using: %s list --add \"example.com\"\n", os.Args[0])
		return
	}
	
	// Filter by search if provided
	if searchCN != "" {
		var filtered []string
		searchLower := strings.ToLower(searchCN)
		for _, cn := range commonNames {
			if strings.Contains(strings.ToLower(cn), searchLower) {
				filtered = append(filtered, cn)
			}
		}
		commonNames = filtered
		
		if len(commonNames) == 0 {
			fmt.Printf("No common names matching '%s' found.\n", searchCN)
			return
		}
	}
	
	// Display common names
	fmt.Printf("Common Names (%d):\n", len(commonNames))
	for i, cn := range commonNames {
		fmt.Printf("  %d. %s\n", i+1, cn)
		
		// Check if CSR/key files exist
		configDir, _, _, _ := config.InitPaths()
		safeFileName := sanitizeFileName(cn)
		csrFile := filepath.Join(configDir, safeFileName+".csr")
		keyFile := filepath.Join(configDir, safeFileName+".key")
		
		var files []string
		if _, err := os.Stat(csrFile); err == nil {
			files = append(files, "CSR")
		}
		if _, err := os.Stat(keyFile); err == nil {
			files = append(files, "KEY")
		}
		
		if len(files) > 0 {
			fmt.Printf("     [%s]\n", strings.Join(files, ", "))
		}
	}
}