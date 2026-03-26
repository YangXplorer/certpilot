package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type CertDeployment struct {
	CAPath  string
	CrtPath string
	KeyPath string
}

func DeploySSLCertificates(client *SSHClient, deployment *CertDeployment, localCertDir string, domain string) error {
	safeFileName := SanitizeFileName(domain)

	// New format (preferred)
	newFormatFiles := map[string]string{
		filepath.Join(localCertDir, "ca.pem"):   deployment.CAPath,
		filepath.Join(localCertDir, "cert.pem"): deployment.CrtPath,
		filepath.Join(localCertDir, "key.pem"):  deployment.KeyPath,
	}

	// Legacy format (fallback)
	legacyFormatFiles := map[string]string{
		filepath.Join(localCertDir, safeFileName+".ca"):  deployment.CAPath,
		filepath.Join(localCertDir, safeFileName+".crt"): deployment.CrtPath,
		filepath.Join(localCertDir, safeFileName+".key"): deployment.KeyPath,
	}

	// Try new format first
	files := newFormatFiles
	useLegacy := false
	for localFile := range newFormatFiles {
		if _, err := os.Stat(localFile); os.IsNotExist(err) {
			files = legacyFormatFiles
			useLegacy = true
			break
		}
	}

	if useLegacy {
		fmt.Println("Warning: Using legacy file format (domain.ca/domain.crt/domain.key).")
		fmt.Println("  Please migrate to the new format: ca.pem, cert.pem, key.pem")
	}

	for localFile, remotePath := range files {
		if _, err := os.Stat(localFile); err != nil {
			if os.IsNotExist(err) {
				return fmt.Errorf("local file %s does not exist", localFile)
			}
			return fmt.Errorf("error checking file %s: %v", localFile, err)
		}

		fmt.Printf("Backing up %s...\n", remotePath)
		if err := client.BackupFile(remotePath); err != nil {
			fmt.Printf("Warning: Could not backup %s (file might not exist): %v\n", remotePath, err)
		}

		fmt.Printf("Uploading %s to %s...\n", localFile, remotePath)
		if err := client.UploadFile(localFile, remotePath); err != nil {
			return fmt.Errorf("failed to upload %s: %v", localFile, err)
		}
	}

	return nil
}

func ReloadWebServer(client *SSHClient, serverType string) error {
	var command string

	switch strings.ToLower(serverType) {
	case "httpd", "apache":
		command = "sudo systemctl reload httpd || sudo service httpd reload"
	case "nginx":
		command = "sudo systemctl reload nginx || sudo service nginx reload"
	case "apache2":
		command = "sudo systemctl reload apache2 || sudo service apache2 reload"
	default:
		return fmt.Errorf("unsupported server type: %s", serverType)
	}

	fmt.Printf("Reloading %s service...\n", serverType)
	output, err := client.ExecuteCommand(command)
	if err != nil {
		return fmt.Errorf("failed to reload service: %v\nOutput: %s", err, output)
	}

	fmt.Printf("Service reloaded successfully: %s\n", strings.TrimSpace(output))
	return nil
}

func ValidateSSLConfig(client *SSHClient, serverType string) error {
	var command string

	switch strings.ToLower(serverType) {
	case "httpd", "apache":
		command = "sudo httpd -t"
	case "nginx":
		command = "sudo nginx -t"
	case "apache2":
		command = "sudo apache2ctl -t"
	default:
		return fmt.Errorf("unsupported server type: %s", serverType)
	}

	fmt.Printf("Validating %s configuration...\n", serverType)
	output, err := client.ExecuteCommand(command)
	if err != nil {
		if strings.Contains(strings.ToLower(output), "syntax ok") ||
			strings.Contains(strings.ToLower(output), "test is successful") {
			fmt.Printf("Configuration is valid: %s\n", strings.TrimSpace(output))
			return nil
		}
		return fmt.Errorf("configuration validation failed: %v\nOutput: %s", err, output)
	}

	fmt.Printf("Configuration is valid: %s\n", strings.TrimSpace(output))
	return nil
}

// SanitizeFileName replaces characters that might cause issues in file names
func SanitizeFileName(name string) string {
	replacer := strings.NewReplacer(
		"/", "_",
		"\\", "_",
		":", "_",
		"*", "_",
		"?", "_",
		"\"", "_",
		"<", "_",
		">", "_",
		"|", "_",
		" ", "_",
	)
	return replacer.Replace(name)
}
