package cmd

import (
	"fmt"
	"certpilot/src/config"
	"certpilot/src/internal"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/manifoldco/promptui"
	"github.com/spf13/cobra"
)

var generateCmd = &cobra.Command{
	Use:     "new",
	Aliases: []string{"generate"},
	Short:   "Generate a new CSR and private key",
	Long:    `Generate a new Certificate Signing Request (CSR) and private key using OpenSSL.`,
	Run:     runGenerate,
}

func init() {
	// Add flags for generate command
	generateCmd.Flags().StringVarP(&cnFlag, "cn", "c", "", "Common Name (CN) for the certificate")
	generateCmd.Flags().StringVarP(&emailFlag, "email", "e", "", "Email address for the certificate")
	generateCmd.Flags().StringVar(&countryFlag, "country", "", "Country code (C)")
	generateCmd.Flags().StringVar(&stateFlag, "state", "", "State or Province (ST)")
	generateCmd.Flags().StringVar(&localityFlag, "locality", "", "Locality or City (L)")
	generateCmd.Flags().StringVarP(&orgFlag, "org", "o", "", "Organization (O)")
	generateCmd.Flags().StringVar(&orgUnitFlag, "ou", "", "Organizational Unit (OU)")
	generateCmd.Flags().StringVarP(&outputDirFlag, "output", "d", "", "Output directory for CSR and key files")
	generateCmd.Flags().IntVar(&keySizeFlag, "key-size", 2048, "RSA key size in bits")
	generateCmd.Flags().BoolVar(&noInteractive, "no-interactive", false, "Run in non-interactive mode")
}

func createEmptyFile(path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	return file.Close()
}

func runGenerate(cmd *cobra.Command, args []string) {
	configDir, configFile, cnFile, err := config.InitPaths()
	if err != nil {
		fmt.Printf("Error initializing paths: %v\n", err)
		return
	}

	// Set output directory
	if outputDirFlag != "" {
		configDir = outputDirFlag
		// Ensure output directory exists
		if err := os.MkdirAll(configDir, 0755); err != nil {
			fmt.Printf("Error creating output directory: %v\n", err)
			return
		}
	}

	// Read defaults from config file
	configValues, _ := config.ReadConfigValues(configFile)
	if countryFlag == "" {
		countryFlag = configValues.Country
	}
	if stateFlag == "" {
		stateFlag = configValues.State
	}
	if localityFlag == "" {
		localityFlag = configValues.Locality
	}
	if orgFlag == "" {
		orgFlag = configValues.Org
	}
	if orgUnitFlag == "" {
		orgUnitFlag = configValues.OrgUnit
	}

	var cn, email string

	// Check if we're in non-interactive mode
	if noInteractive || (cnFlag != "" && emailFlag != "") {
		// Non-interactive mode
		if cnFlag == "" || emailFlag == "" {
			fmt.Println("Error: Both --cn and --email are required in non-interactive mode")
			cmd.Help()
			return
		}
		cn = cnFlag
		email = emailFlag

		// Validate email
		if err := validateEmailFormat(email); err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}

		// Save CN to file if it's new
		commonNames, _ := internal.LoadCommonNames(cnFile)
		if !contains(commonNames, cn) {
			if err := appendToCNFile(cnFile, cn); err != nil {
				fmt.Printf("Warning: Failed to save CN to list: %v\n", err)
			}
		}
	} else {
		// Interactive mode
		for {
			// Load Common Name (CN) options from file
			commonNames, err := internal.LoadCommonNames(cnFile)
			if err != nil || len(commonNames) == 0 {
				fmt.Println("No common names found. Please add entries to cn.txt first.")
				return
			}
			commonNames = append(commonNames, "Add new CN")

			// Create interactive prompt
			prompt := promptui.Select{
				Label: "Select the Common Name (CN)",
				Items: commonNames,
				Templates: &promptui.SelectTemplates{
					Active:   `{{ "> " | green }}{{ . | green }}`,
					Inactive: `  {{ . }}`,
					Selected: `{{ "> " | green | bold }}{{ . | green | bold }}`,
				},
				Pointer: promptui.PipeCursor,
				Size:    10, // Show max 10 items at once
			}

			// Get user selection
			_, cn, err = prompt.Run()
			if err != nil {
				fmt.Printf("Prompt failed: %v\n", err)
				return
			}

			// Handle "Add new CN" option
			if cn == "Add new CN" {
				if _, err = config.EnsureFileWithContent(false); err != nil {
					fmt.Printf("Failed to update cn.txt: %v\n", err)
					continue
				}
			} else {
				fmt.Printf("Selected: %s\n", cn)
				break
			}
		}

		// Prompt for email
		promptEmail := promptui.Prompt{
			Label:    "Enter the email address",
			Validate: validateEmailFormat,
		}

		email, err = promptEmail.Run()
		if err != nil {
			fmt.Printf("Prompt failed: %v\n", err)
			return
		}
	}

	// Show progress
	fmt.Println("\nGenerating CSR with the following details:")
	fmt.Printf("  Common Name (CN): %s\n", cn)
	fmt.Printf("  Email: %s\n", email)
	fmt.Printf("  Country: %s\n", countryFlag)
	fmt.Printf("  State: %s\n", stateFlag)
	fmt.Printf("  Locality: %s\n", localityFlag)
	fmt.Printf("  Organization: %s\n", orgFlag)
	fmt.Printf("  Organizational Unit: %s\n", orgUnitFlag)
	fmt.Printf("  Key Size: %d bits\n", keySizeFlag)
	fmt.Println()

	// Build subject string with configurable values
	subj := fmt.Sprintf("/C=%s/ST=%s/L=%s/O=%s/OU=%s/CN=%s/emailAddress=%s",
		countryFlag, stateFlag, localityFlag, orgFlag, orgUnitFlag, cn, email)

	// Create domain-specific directory
	safeFileName := internal.SanitizeFileName(cn)
	domainDir := filepath.Join(configDir, safeFileName)

	// Create the domain directory if it doesn't exist
	if err := os.MkdirAll(domainDir, 0755); err != nil {
		fmt.Printf("Error creating domain directory: %v\n", err)
		return
	}

	// Define output files in the domain directory
	keyFile := filepath.Join(domainDir, "key.pem")
	csrFile := filepath.Join(domainDir, safeFileName+".csr")
	crtFile := filepath.Join(domainDir, "cert.pem")
	caFile := filepath.Join(domainDir, "ca.pem")

	// Check if files already exist
	if _, err := os.Stat(keyFile); err == nil {
		if !noInteractive {
			fmt.Printf("Warning: Key file %s already exists. Continue? (y/N): ", keyFile)
			var response string
			fmt.Scanln(&response)
			if strings.ToLower(response) != "y" {
				fmt.Println("Operation cancelled.")
				return
			}
		}
	}

	// Build OpenSSL command with configurable key size
	keySpec := fmt.Sprintf("rsa:%d", keySizeFlag)
	opensslCmd := exec.Command("openssl", "req", "-new", "-newkey", keySpec, "-nodes",
		"-keyout", keyFile, "-out", csrFile, "-subj", subj, "-config", configFile)

	// Show progress
	fmt.Print("Generating CSR and private key...")

	// Run OpenSSL command
	output, err := opensslCmd.CombinedOutput()
	if err != nil {
		fmt.Println(" Failed!")
		fmt.Printf("Error executing OpenSSL: %v\n", err)
		if len(output) > 0 {
			fmt.Printf("OpenSSL output: %s\n", output)
		}
		return
	}

	fmt.Println(" Done!")

	// Create empty CRT and CA files
	fmt.Print("Creating placeholder files...")
	if err := createEmptyFile(crtFile); err != nil {
		fmt.Printf(" Warning: Could not create cert file: %v\n", err)
	} else if err := createEmptyFile(caFile); err != nil {
		fmt.Printf(" Warning: Could not create CA file: %v\n", err)
	} else {
		fmt.Println(" Done!")
	}

	// Success message
	fmt.Println("\n--- CSR generated successfully!")
	fmt.Printf("  Domain directory: %s\n", domainDir)
	fmt.Printf("  CSR file: %s\n", csrFile)
	fmt.Printf("  Key file: %s\n", keyFile)
	fmt.Printf("  Certificate file (empty): %s\n", crtFile)
	fmt.Printf("  CA file (empty): %s\n", caFile)

	// Show CSR content if in verbose mode
	if !noInteractive {
		fmt.Println("\nTo view the CSR details, run:")
		fmt.Printf("  openssl req -text -noout -verify -in %s\n", csrFile)
	}
}
