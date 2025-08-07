package cmd

import (
	"fmt"
	"mcsr/src/config"
	"mcsr/src/internal"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/manifoldco/promptui"
	"github.com/spf13/cobra"
)

var (
	version = "2.3.0"
	
	// Command line flags
	cnFlag          string
	emailFlag       string
	countryFlag     string
	stateFlag       string
	localityFlag    string
	orgFlag         string
	orgUnitFlag     string
	outputDirFlag   string
	keySizeFlag     int
	noInteractive   bool
	listCNs         bool
	showVersion     bool
)

func Execute() error {
	config.InitConfig()
	return rootCmd.Execute()
}

// 创建一个根命令，用于 CLI 工具的入口点
var rootCmd = &cobra.Command{
	Use:   "make-csr",
	Short: "A simple CLI tool to generate OpenSSL CSR files",
	Long: `make-csr-cli is a command-line tool that helps you generate Certificate Signing Requests (CSRs)
with an interactive interface or through command-line flags.

Features:
  - Interactive mode for easy CSR generation
  - Non-interactive mode for automation
  - Manage and reuse common names
  - Customizable certificate details

Use "make-csr --help" for more information about a command.`,
	Run: runGenerateCSR,
}

func init() {
	// Add global flags
	rootCmd.PersistentFlags().BoolVarP(&showVersion, "version", "v", false, "Show version information")
	
	// Add subcommands
	rootCmd.AddCommand(generateCmd)
	rootCmd.AddCommand(configCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(deployCmd)
	
	// Set default command behavior
	rootCmd.CompletionOptions.DisableDefaultCmd = true
}

func runGenerateCSROriginal(cmd *cobra.Command, args []string) {
	configDir, configFile, cnFile, err := config.InitPaths()
	if err != nil {
		fmt.Printf("設定パスの取得に失敗しました: %v\n", err)
		return
	}

	var cn string
	for {
		// 从文件中读取 Common Name (CN) 选项列表
		commonNames, err := internal.LoadCommonNames(cnFile)
		if err != nil || len(commonNames) == 0 {
			fmt.Println("cn.txtが空または存在しません。cn.txtにコモンネーム（CN）エントリを追加してから再試行してください。")
			return
		}
		commonNames = append(commonNames, "新しいCNを入力")
		// 自定义 promptui 的选择项样式
		prompt := promptui.Select{
			Label: "コモンネーム (CN) を選択してください。（Select the Common Name (CN)）",
			Items: commonNames,
			Templates: &promptui.SelectTemplates{
				Active:   `{{ "> " | green }}{{ . | green }}`,               // 选中项的前缀和显示样式
				Inactive: `  {{ . }}`,                                       // 非选中项的显示样式
				Selected: `{{ "> " | green | bold }}{{ . | green | bold }}`, // 选中后确认显示样式
			},
			Pointer: promptui.PipeCursor, // 使用 | 作为光标
		}

		// 获取用户选择的索引和值
		_, cn, err = prompt.Run()
		if err != nil {
			fmt.Printf("プロンプトが失敗しました: %v\n", err)
			return
		}
		// 如果用户选择了 "Add new CN" 选项，提示用户输入新的 CN
		if cn == "新しいCNを入力" {
			if _, err = config.EnsureFileWithContent(false); err != nil {
				fmt.Printf("cn.txtファイルの確認に失敗しました: %v\n", err)
				continue
			}
		} else {
			// 用户选择了其他 CN，退出循环
			fmt.Printf("選択されました: %s\n", cn)
			break
		}
	}

	// 提示用户输入 emailAddress，并添加邮件地址格式检查
	validateEmail := func(input string) error {
		// 使用正则表达式检查邮箱格式
		re := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
		if !re.MatchString(input) {
			return fmt.Errorf("無効なメールアドレスです（Invalid email address）")
		}
		return nil
	}

	promptEmail := promptui.Prompt{
		Label:    "承認メールアドレスを入れてください。（Enter the email address）",
		Validate: validateEmail,
	}

	email, err := promptEmail.Run()
	if err != nil {
		fmt.Printf("プロンプトが失敗しました: %v\n", err)
		return
	}

	// 构建 -subj 参数字符串
	subj := fmt.Sprintf("/C=JP/ST=Tokyo/L=CHUOU-KU/O=BRIDGE CO.,LTD./OU=BRIDGE CO.,LTD./CN=%s/emailAddress=%s", cn, email)

	// Create domain-specific directory
	safeFileName := sanitizeFileName(cn)
	domainDir := filepath.Join(configDir, safeFileName)
	
	// Create the domain directory if it doesn't exist
	if err := os.MkdirAll(domainDir, 0755); err != nil {
		fmt.Printf("Error creating domain directory: %v\n", err)
		return
	}
	
	// Define output files in the domain directory with domain prefix
	keyFile := filepath.Join(domainDir, safeFileName+".key")
	csrFile := filepath.Join(domainDir, safeFileName+".csr")
	crtFile := filepath.Join(domainDir, safeFileName+".crt")
	caFile := filepath.Join(domainDir, safeFileName+".ca")
	
	// Check if files already exist
	if _, err := os.Stat(keyFile); err == nil {
		fmt.Printf("Warning: Key file %s already exists. Continue? (y/N): ", keyFile)
		var response string
		fmt.Scanln(&response)
		if strings.ToLower(response) != "y" {
			fmt.Println("Operation cancelled.")
			return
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
	fmt.Println("\n✓ CSR generated successfully!")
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

// runGenerateCSR is kept for backward compatibility - runs generate by default
func runGenerateCSR(cmd *cobra.Command, args []string) {
	// If version flag is set, show version
	if showVersion {
		fmt.Printf("make-csr-cli version %s\n", version)
		return
	}
	
	// If no subcommand provided, run generate in interactive mode
	if len(args) == 0 && cmd.Name() == "make-csr" {
		generateCmd.Run(generateCmd, args)
		return
	}
	
	// Otherwise show help
	cmd.Help()
}

// Helper functions
func validateEmailFormat(input string) error {
	re := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !re.MatchString(input) {
		return fmt.Errorf("invalid email address format")
	}
	return nil
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func appendToCNFile(cnFile, cn string) error {
	file, err := os.OpenFile(cnFile, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()
	
	_, err = file.WriteString(cn + "\n")
	return err
}

func sanitizeFileName(name string) string {
	// Replace characters that might cause issues in file names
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
