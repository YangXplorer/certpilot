package cmd

import (
	"fmt"
	"mcsr/src/config"
	"os"

	"github.com/spf13/cobra"
)

var (
	showConfig bool
	editConfig bool
	resetConfig bool
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage configuration settings",
	Long:  `View, edit, or reset the make-csr-cli configuration.`,
	Run:   runConfig,
}

func init() {
	configCmd.Flags().BoolVarP(&showConfig, "show", "s", false, "Show current configuration")
	configCmd.Flags().BoolVarP(&editConfig, "edit", "e", false, "Edit configuration interactively")
	configCmd.Flags().BoolVarP(&resetConfig, "reset", "r", false, "Reset configuration to defaults")
}

func runConfig(cmd *cobra.Command, args []string) {
	configDir, configFile, _, err := config.InitPaths()
	if err != nil {
		fmt.Printf("Error initializing paths: %v\n", err)
		return
	}
	
	// If no flags provided, show help
	if !showConfig && !editConfig && !resetConfig {
		cmd.Help()
		return
	}
	
	if showConfig {
		fmt.Println("Current Configuration:")
		fmt.Printf("  Config Directory: %s\n", configDir)
		fmt.Printf("  Config File: %s\n", configFile)
		
		// Read and display OpenSSL config
		content, err := os.ReadFile(configFile)
		if err != nil {
			fmt.Printf("Error reading config file: %v\n", err)
			return
		}
		
		fmt.Println("\nOpenSSL Configuration:")
		fmt.Println(string(content))
	}
	
	if editConfig {
		fmt.Println("Opening configuration for editing...")
		if _, err := config.EnsureFileWithContent(true); err != nil {
			fmt.Printf("Error editing configuration: %v\n", err)
			return
		}
		fmt.Println("Configuration updated successfully!")
	}
	
	if resetConfig {
		fmt.Print("Are you sure you want to reset the configuration? (y/N): ")
		var response string
		fmt.Scanln(&response)
		if response != "y" && response != "Y" {
			fmt.Println("Reset cancelled.")
			return
		}
		
		// Remove config directory
		if err := os.RemoveAll(configDir); err != nil {
			fmt.Printf("Error removing config directory: %v\n", err)
			return
		}
		
		// Reinitialize
		config.InitConfig()
		fmt.Println("Configuration reset successfully!")
	}
}