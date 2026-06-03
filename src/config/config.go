package config

import (
	"bufio"
	"fmt"
	"certpilot/src/internal"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type ConfigValues struct {
	Country  string
	State    string
	Locality string
	Org      string
	OrgUnit  string
}

func ReadConfigValues(configFile string) (*ConfigValues, error) {
	content, err := os.ReadFile(configFile)
	if err != nil {
		return &ConfigValues{}, err
	}

	values := &ConfigValues{}
	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		switch key {
		case "C":
			values.Country = val
		case "ST":
			values.State = val
		case "L":
			values.Locality = val
		case "O":
			values.Org = val
		case "OU":
			values.OrgUnit = val
		}
	}
	return values, nil
}

// InitPaths initializes configuration file paths
func InitPaths() (configDir, configFile, cnFile string, err error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", "", "", fmt.Errorf("failed to get user home directory: %w", err)
	}

	if runtime.GOOS == "windows" {
		configDir = filepath.Join(homeDir, ".config", "openssl")
	} else {
		configDir = filepath.Join(homeDir, ".config/openssl")
	}
	configFile = filepath.Join(configDir, "openssl.conf")
	cnFile = filepath.Join(configDir, "cn.txt")

	return configDir, configFile, cnFile, nil
}

// InitConfig ensures config directory, config file, and cn.txt exist
func InitConfig() error {
	configDir, configFile, _, err := InitPaths()
	if err != nil {
		return fmt.Errorf("failed to get config paths: %v", err)
	}

	if err := ensureDirectory(configDir); err != nil {
		return fmt.Errorf("failed to ensure config directory: %w", err)
	}

	if err := ensureConfigFile(configFile); err != nil {
		return fmt.Errorf("failed to ensure config file: %w", err)
	}

	if _, err := EnsureFileWithContent(true); err != nil {
		return fmt.Errorf("failed to ensure cn.txt file: %w", err)
	}

	return nil
}

func ensureDirectory(path string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := os.MkdirAll(path, 0755); err != nil {
			return fmt.Errorf("failed to create directory '%s': %w", path, err)
		}
	}
	return nil
}

func promptRequired(prompt string) string {
	for {
		val := internal.UserCommandInput(prompt, "")
		if val != "" {
			return val
		}
		fmt.Println("  This field is required.")
	}
}

func ensureConfigFile(path string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		fmt.Println("Configuration file not found. Please provide the following details:")

		country := promptRequired("? Enter Country Code (C): ")
		state := promptRequired("? Enter State/Province (ST): ")
		locality := promptRequired("? Enter Locality/City (L): ")
		organization := promptRequired("? Enter Organization (O): ")
		orgUnit := promptRequired("? Enter Organizational Unit (OU): ")

		configContent := fmt.Sprintf(`
[ req ]
default_bits        = 2048
default_keyfile     = openssl-default.key
distinguished_name  = req_distinguished_name
prompt              = no

[ req_distinguished_name ]
C  = %s
ST = %s
L  = %s
O  = %s
OU = %s
`, country, state, locality, organization, orgUnit)

		file, err := os.Create(path)
		if err != nil {
			return fmt.Errorf("failed to create config file '%s': %w", path, err)
		}
		defer file.Close()

		if _, err := file.WriteString(configContent); err != nil {
			return fmt.Errorf("failed to write to config file '%s': %w", path, err)
		}
	}
	return nil
}

// EnsureFileWithContent ensures cn.txt exists with content
func EnsureFileWithContent(init bool) (cn string, err error) {
	_, _, cnFile, err := InitPaths()
	if err != nil {
		return "", fmt.Errorf("failed to get paths: %w", err)
	}

	fileExists := false
	if _, err := os.Stat(cnFile); err == nil {
		fileExists = true
	}

	var input string
	if !fileExists {
		input = internal.UserCommandInput("No common names found. Would you like to add some? [Y/n]: ", "y")
	} else if !init {
		input = internal.UserCommandInput("Would you like to add new common names? [Y/n]: ", "y")
	} else {
		return "", nil
	}

	if strings.ToLower(input) != "y" {
		fmt.Printf("No changes made to '%s'.\n", cnFile)
		return "n", nil
	}

	// Open file in append mode or create new file
	file, err := os.OpenFile(cnFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return "", fmt.Errorf("failed to open file '%s': %w", cnFile, err)
	}
	defer file.Close()

	fmt.Println("Enter common names (one per line). Type 'END' on a new line to finish:")
	reader := bufio.NewReader(os.Stdin)
	var lines []string
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		line = strings.TrimSpace(line)
		if strings.ToLower(line) == "end" {
			break
		}
		if line != "" {
			lines = append(lines, line)
		}
	}

	content := strings.Join(lines, "\n")
	if content == "" && !fileExists {
		fmt.Println("No common names added. You can add them later using: certpilot domain add <domain>")
		// Create empty file
		if _, err := os.Create(cnFile); err != nil {
			return "", fmt.Errorf("failed to create file '%s': %w", cnFile, err)
		}
		return "", nil
	}

	if content != "" {
		if _, err := file.WriteString(content + "\n"); err != nil {
			return "", fmt.Errorf("failed to write to file '%s': %w", cnFile, err)
		}
		fmt.Printf("Successfully added new content to '%s'.\n", cnFile)
	} else {
		fmt.Println("No new content added.")
	}

	return cn, nil
}
