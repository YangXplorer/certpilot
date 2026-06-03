package cmd

import (
	"fmt"
	"certpilot/src/config"
	"os"

	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage configuration settings",
	Long:  "View, edit, or reset the certpilot configuration.",
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration",
	Run:   runConfigShow,
}

var configEditCmd = &cobra.Command{
	Use:   "edit",
	Short: "Edit configuration interactively",
	Run:   runConfigEdit,
}

var configResetCmd = &cobra.Command{
	Use:   "reset",
	Short: "Reset configuration to defaults",
	Run:   runConfigReset,
}

func init() {
	configCmd.AddCommand(configShowCmd)
	configCmd.AddCommand(configEditCmd)
	configCmd.AddCommand(configResetCmd)
}

func runConfigShow(cmd *cobra.Command, args []string) {
	configDir, configFile, _, err := config.InitPaths()
	if err != nil {
		fmt.Printf("Error initializing paths: %v\n", err)
		return
	}

	fmt.Println("Current Configuration:")
	fmt.Printf("  Config Directory: %s\n", configDir)
	fmt.Printf("  Config File: %s\n", configFile)

	content, err := os.ReadFile(configFile)
	if err != nil {
		fmt.Printf("Error reading config file: %v\n", err)
		return
	}

	fmt.Println("\nOpenSSL Configuration:")
	fmt.Println(string(content))
}

func runConfigEdit(cmd *cobra.Command, args []string) {
	fmt.Println("Opening configuration for editing...")
	if _, err := config.EnsureFileWithContent(true); err != nil {
		fmt.Printf("Error editing configuration: %v\n", err)
		return
	}
	fmt.Println("Configuration updated successfully!")
}

func runConfigReset(cmd *cobra.Command, args []string) {
	configDir, _, _, err := config.InitPaths()
	if err != nil {
		fmt.Printf("Error initializing paths: %v\n", err)
		return
	}

	fmt.Print("Are you sure you want to reset the configuration? (y/N): ")
	var response string
	fmt.Scanln(&response)
	if response != "y" && response != "Y" {
		fmt.Println("Reset cancelled.")
		return
	}

	if err := os.RemoveAll(configDir); err != nil {
		fmt.Printf("Error removing config directory: %v\n", err)
		return
	}

	config.InitConfig()
	fmt.Println("Configuration reset successfully!")
}
