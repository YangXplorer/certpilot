package cmd

import (
	"fmt"
	"mcsr/src/internal"
	"os"
	"path/filepath"
	"strings"

	"github.com/manifoldco/promptui"
	"github.com/spf13/cobra"
)

var (
	sshHost      string
	sshConfig    string
	domain       string
	certDir      string
	serverType   string
	caPath       string
	crtPath      string
	keyPath      string
	skipValidate bool
	skipReload   bool
)

var deployCmd = &cobra.Command{
	Use:   "deploy",
	Short: "Deploy SSL certificates to remote server via SSH",
	Long: `Deploy SSL certificates to a remote server using SSH connection.
This command will:
1. Read SSH configuration from ~/.ssh/config
2. Connect to the specified server
3. Upload certificate files (CA, CRT, KEY)
4. Validate the web server configuration
5. Reload the web server to apply new certificates

Example:
  make-csr deploy --host myserver --domain www.example.com
  make-csr deploy --host myserver --domain www.example.com --server nginx
  make-csr deploy --host myserver --domain www.example.com --ca-path /custom/path/ca.crt`,
	Run: runDeploy,
}

func init() {
	homeDir, _ := os.UserHomeDir()
	defaultSSHConfig := filepath.Join(homeDir, ".ssh", "config")

	deployCmd.Flags().StringVarP(&sshHost, "host", "H", "", "SSH host name from SSH config (required)")
	deployCmd.Flags().StringVar(&sshConfig, "ssh-config", defaultSSHConfig, "Path to SSH config file")
	deployCmd.Flags().StringVarP(&domain, "domain", "d", "", "Domain name for the certificate (required)")
	deployCmd.Flags().StringVar(&certDir, "cert-dir", "", "Local directory containing certificate files (default: ~/.config/openssl/<domain>/)")
	deployCmd.Flags().StringVarP(&serverType, "server", "s", "httpd", "Web server type (httpd, nginx, apache2)")
	deployCmd.Flags().StringVar(&caPath, "ca-path", "", "Custom remote CA file path")
	deployCmd.Flags().StringVar(&crtPath, "crt-path", "", "Custom remote certificate file path")
	deployCmd.Flags().StringVar(&keyPath, "key-path", "", "Custom remote key file path")
	deployCmd.Flags().BoolVar(&skipValidate, "skip-validate", false, "Skip configuration validation")
	deployCmd.Flags().BoolVar(&skipReload, "skip-reload", false, "Skip service reload")

	deployCmd.MarkFlagRequired("host")
	deployCmd.MarkFlagRequired("domain")
}

func runDeploy(cmd *cobra.Command, args []string) {
	if sshHost == "" || domain == "" {
		cmd.Help()
		return
	}

	// Set default cert directory if not specified
	if certDir == "" {
		homeDir, _ := os.UserHomeDir()
		certDir = filepath.Join(homeDir, ".config", "openssl", domain)
	}

	sshConfigs, err := internal.ParseSSHConfig(sshConfig)
	if err != nil {
		fmt.Printf("Failed to parse SSH config: %v\n", err)
		return
	}

	hostConfig, exists := sshConfigs[sshHost]
	if !exists {
		fmt.Printf("Host '%s' not found in SSH config\n", sshHost)
		fmt.Println("Available hosts:")
		for host := range sshConfigs {
			fmt.Printf("  - %s\n", host)
		}
		return
	}

	deployment := &internal.CertDeployment{
		CAPath:  getRemotePath(caPath, "/etc/httpd/conf/ssl.ca", domain, ".ca"),
		CrtPath: getRemotePath(crtPath, "/etc/httpd/conf/ssl.crt", domain, ".crt"),
		KeyPath: getRemotePath(keyPath, "/etc/httpd/conf/ssl.key", domain, ".key"),
	}

	if !noInteractive {
		fmt.Println("\n=== SSL Certificate Deployment ===")
		fmt.Printf("Host: %s (%s@%s:%s)\n", sshHost, hostConfig.User, hostConfig.Hostname, hostConfig.Port)
		fmt.Printf("Domain: %s\n", domain)
		fmt.Printf("Server Type: %s\n", serverType)
		fmt.Println("\nRemote paths:")
		fmt.Printf("  CA:  %s\n", deployment.CAPath)
		fmt.Printf("  CRT: %s\n", deployment.CrtPath)
		fmt.Printf("  KEY: %s\n", deployment.KeyPath)
		
		prompt := promptui.Prompt{
			Label:     "Continue with deployment",
			IsConfirm: true,
		}
		
		result, err := prompt.Run()
		if err != nil || strings.ToLower(result) != "y" {
			fmt.Println("Deployment cancelled.")
			return
		}
	}

	fmt.Printf("\nConnecting to %s...\n", sshHost)
	client, err := internal.NewSSHClient(hostConfig)
	if err != nil {
		fmt.Printf("Failed to connect: %v\n", err)
		return
	}
	defer client.Close()
	fmt.Println("Connected successfully!")

	fmt.Println("\nDeploying certificates...")
	if err := internal.DeploySSLCertificates(client, deployment, certDir, domain); err != nil {
		fmt.Printf("Failed to deploy certificates: %v\n", err)
		return
	}
	fmt.Println("Certificates deployed successfully!")

	if !skipValidate {
		fmt.Println("\nValidating configuration...")
		if err := internal.ValidateSSLConfig(client, serverType); err != nil {
			fmt.Printf("Configuration validation failed: %v\n", err)
			fmt.Println("Please check the configuration manually.")
			return
		}
	}

	if !skipReload {
		fmt.Println("\nReloading web server...")
		if err := internal.ReloadWebServer(client, serverType); err != nil {
			fmt.Printf("Failed to reload service: %v\n", err)
			fmt.Println("Please reload the service manually.")
			return
		}
	}

	fmt.Println("\n✓ SSL certificate deployment completed successfully!")
	fmt.Printf("  Domain: %s\n", domain)
	fmt.Printf("  Server: %s\n", sshHost)
	fmt.Println("\nThe new SSL certificate is now active.")
}

func getRemotePath(customPath, defaultDir, domain, extension string) string {
	if customPath != "" {
		return customPath
	}
	return filepath.Join(defaultDir, domain+extension)
}