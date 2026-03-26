package internal

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

type SSHConfig struct {
	Host         string
	Hostname     string
	User         string
	Port         string
	IdentityFile string
}

func ParseSSHConfig(configPath string) (map[string]*SSHConfig, error) {
	file, err := os.Open(configPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	configs := make(map[string]*SSHConfig)
	scanner := bufio.NewScanner(file)
	var currentHost *SSHConfig

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}

		key := strings.ToLower(parts[0])
		value := strings.Join(parts[1:], " ")

		switch key {
		case "host":
			if currentHost != nil && currentHost.Host != "" {
				configs[currentHost.Host] = currentHost
			}
			currentHost = &SSHConfig{
				Host: value,
				Port: "22",
			}
		case "hostname":
			if currentHost != nil {
				currentHost.Hostname = value
			}
		case "user":
			if currentHost != nil {
				currentHost.User = value
			}
		case "port":
			if currentHost != nil {
				currentHost.Port = value
			}
		case "identityfile":
			if currentHost != nil {
				expandedPath := expandTilde(value)
				currentHost.IdentityFile = expandedPath
			}
		}
	}

	if currentHost != nil && currentHost.Host != "" {
		configs[currentHost.Host] = currentHost
	}

	return configs, scanner.Err()
}

func expandTilde(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, path[2:])
	}
	return path
}

type SSHClient struct {
	client *ssh.Client
	sftp   *sftp.Client
}

func NewSSHClient(config *SSHConfig) (*SSHClient, error) {
	key, err := os.ReadFile(config.IdentityFile)
	if err != nil {
		return nil, fmt.Errorf("unable to read private key: %v", err)
	}

	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return nil, fmt.Errorf("unable to parse private key: %v", err)
	}

	sshConfig := &ssh.ClientConfig{
		User: config.User,
		Auth: []ssh.AuthMethod{
			ssh.PublicKeys(signer),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	address := fmt.Sprintf("%s:%s", config.Hostname, config.Port)
	client, err := ssh.Dial("tcp", address, sshConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to dial: %v", err)
	}

	sftpClient, err := sftp.NewClient(client)
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to create SFTP client: %v", err)
	}

	return &SSHClient{
		client: client,
		sftp:   sftpClient,
	}, nil
}

func (c *SSHClient) Close() {
	if c.sftp != nil {
		c.sftp.Close()
	}
	if c.client != nil {
		c.client.Close()
	}
}

func (c *SSHClient) UploadFile(localPath, remotePath string) error {
	srcFile, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("failed to open local file: %v", err)
	}
	defer srcFile.Close()

	// Read file content
	content, err := io.ReadAll(srcFile)
	if err != nil {
		return fmt.Errorf("failed to read local file: %v", err)
	}

	// Convert Windows-style paths to Unix-style paths for remote operations
	remotePath = strings.ReplaceAll(remotePath, "\\", "/")

	// Create temporary file with unique name
	tempPath := fmt.Sprintf("/tmp/temp_cert_%d_%d", os.Getpid(), time.Now().UnixNano())
	tempFile, err := c.sftp.Create(tempPath)
	if err != nil {
		return fmt.Errorf("failed to create temp file: %v", err)
	}

	_, err = tempFile.Write(content)
	tempFile.Close()
	if err != nil {
		return fmt.Errorf("failed to write temp file: %v", err)
	}

	// Create directory with sudo if needed
	dir := filepath.ToSlash(filepath.Dir(remotePath))
	cmd := fmt.Sprintf("sudo mkdir -p %s", dir)
	if _, err := c.ExecuteCommand(cmd); err != nil {
		return fmt.Errorf("failed to create remote directory: %v", err)
	}

	// Move temp file to final location with sudo
	cmd = fmt.Sprintf("sudo mv %s %s", tempPath, remotePath)
	if _, err := c.ExecuteCommand(cmd); err != nil {
		// Clean up temp file
		c.ExecuteCommand(fmt.Sprintf("rm -f %s", tempPath))
		return fmt.Errorf("failed to move file to final location: %v", err)
	}

	// Set appropriate permissions
	cmd = fmt.Sprintf("sudo chmod 644 %s", remotePath)
	if strings.Contains(remotePath, ".key") || strings.Contains(remotePath, "key.pem") {
		cmd = fmt.Sprintf("sudo chmod 600 %s", remotePath)
	}
	c.ExecuteCommand(cmd)

	return nil
}

func (c *SSHClient) ExecuteCommand(command string) (string, error) {
	// Convert any Windows-style paths to Unix-style paths in the command
	command = strings.ReplaceAll(command, "\\", "/")

	session, err := c.client.NewSession()
	if err != nil {
		return "", fmt.Errorf("failed to create session: %v", err)
	}
	defer session.Close()

	output, err := session.CombinedOutput(command)
	if err != nil {
		return string(output), fmt.Errorf("command failed: %v, output: %s", err, output)
	}

	return string(output), nil
}

func (c *SSHClient) BackupFile(remotePath string) error {
	// Convert Windows-style paths to Unix-style paths
	remotePath = strings.ReplaceAll(remotePath, "\\", "/")
	backupPath := remotePath + ".backup"

	// Use sudo for backup operations
	cmd := fmt.Sprintf("sudo cp %s %s", remotePath, backupPath)
	_, err := c.ExecuteCommand(cmd)
	if err != nil {
		return fmt.Errorf("failed to backup file: %v", err)
	}

	return nil
}
