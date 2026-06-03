# 架构设计

本文档描述 certpilot 的代码结构、分层职责与组件交互。

## 1. 分层与职责

| 层 | 包 / 目录 | 职责 | 关键文件 |
|----|-----------|------|----------|
| 包装层 | `lib/` | 按平台选择并执行预编译 Go 二进制 | `index.js`、`install.js` |
| 命令层 | `src/cmd/` | cobra 命令定义、flag 解析、promptui 交互、流程编排 | `root.go`、`generate.go`、`deploy.go`、`config.go`、`domain*.go` |
| 配置层 | `src/config/` | 配置路径解析、首次运行向导、`openssl.conf` / `cn.txt` 读写 | `config.go` |
| 实现层 | `src/internal/` | SSH/SFTP、证书部署、配置校验/重载、工具函数 | `ssh.go`、`deploy.go`、`common_names.go`、`user_input.go` |

依赖方向：**命令层 → 配置层 / 实现层**；配置层 → 实现层（复用 `UserCommandInput`）。实现层不反向依赖上层。

> Go module 名为 `certpilot`，导入路径形如 `certpilot/src/cmd`、`certpilot/src/config`、`certpilot/src/internal`。

## 2. 包结构与导出符号

### `src/cmd`
- `Execute()`：入口，先 `config.InitConfig()` 再 `rootCmd.Execute()`。
- 全局 flag 变量（`cnFlag`、`emailFlag`、… `noInteractive`）定义在 `root.go`，被 `generate`/`deploy` 共用。
- 辅助函数：`validateEmailFormat`、`contains`、`appendToCNFile`。
- 各子命令通过各自文件的 `init()` 注册 flag 与子命令。

### `src/config`
- `InitPaths() (configDir, configFile, cnFile, err)`：解析 `~/.config/openssl/` 下三个路径。
- `InitConfig()`：确保目录、`openssl.conf`、`cn.txt` 存在。
- `ensureConfigFile()`：首次运行向导，交互收集 C/ST/L/O/OU 并写入 `openssl.conf`。
- `ReadConfigValues()`：从 `openssl.conf` 解析组织默认值为 `ConfigValues`。
- `EnsureFileWithContent(init bool)`：交互式批量录入 CN 到 `cn.txt`。

### `src/internal`
- `ssh.go`：
  - `SSHConfig` 结构 + `ParseSSHConfig()`：解析 `~/.ssh/config`。
  - `SSHClient`：封装 `ssh.Client` + `sftp.Client`，方法 `UploadFile`、`ExecuteCommand`、`BackupFile`、`Close`。
  - `NewSSHClient()`：读 IdentityFile、建立连接（当前 `InsecureIgnoreHostKey`）。
- `deploy.go`：
  - `CertDeployment` 结构（CA/Crt/Key 远程路径）。
  - `DeploySSLCertificates()`：新/旧格式探测 + 备份 + 上传。
  - `ReloadWebServer()` / `ValidateSSLConfig()`：按 server 类型分派命令。
  - `SanitizeFileName()`：文件名清洗。
- `common_names.go`：`LoadCommonNames()` 逐行读取 `cn.txt`。
- `user_input.go`：`UserCommandInput()` 带默认值的标准输入。

## 3. 组件交互图

### 3.1 整体启动

```
用户 shell
   │  npm 全局安装的 `certpilot ...`
   ▼
lib/index.js ── 按 platform/arch 选 dist/certpilot-<os>-<arch> ──► spawn 二进制
                                                                      │
                                                              src/main.go
                                                                      │ cmd.Execute()
                                                              config.InitConfig() ─► 确保 conf/cn.txt
                                                                      │
                                                              cobra 路由到子命令
```

### 3.2 `new` 命令交互

```
cmd/generate.go runGenerate
   ├─ config.InitPaths / ReadConfigValues        (配置层: 读组织默认值)
   ├─ internal.LoadCommonNames                    (实现层: 读 cn.txt)
   ├─ promptui.Select / Prompt                    (交互: 选 CN、输入 email)
   ├─ internal.SanitizeFileName                   (实现层: 目录名)
   └─ exec openssl req ...                         (外部: 生成 key/csr)
```

### 3.3 `deploy` 命令交互

```
cmd/deploy.go runDeploy
   ├─ internal.ParseSSHConfig                     (实现层: 读 ~/.ssh/config)
   ├─ promptui.Select                             (交互: 选 host、domain)
   ├─ internal.NewSSHClient                       (实现层: SSH+SFTP 连接)
   ├─ internal.DeploySSLCertificates              (实现层: 备份+上传)
   │     └─ SSHClient.BackupFile / UploadFile / ExecuteCommand
   ├─ internal.ValidateSSLConfig                  (实现层: <server> -t)
   └─ internal.ReloadWebServer                    (实现层: systemctl reload)
```

## 4. npm 包装层设计

`package.json` 的 `bin.certpilot → lib/index.js`，包内携带 `dist/` 预编译二进制：

- **install.js（postinstall）**：按 `process.platform`（darwin/linux/win32）与 `process.arch`（x64→amd64）拼出二进制名，校验存在性，Unix 下 `chmod 0755`；缺失时给出报错指引。
- **index.js（运行时）**：同样拼名，`spawn(binaryPath, argv.slice(2), {stdio:'inherit'})`，透传退出码与错误。

平台映射在两处重复定义，新增平台需同步修改（连同 `build.sh`）。

## 5. 构建产物

- `build.sh`：从 `root.go` 提取 `version`，对 5 个目标（darwin/linux × amd64/arm64、windows/amd64）交叉编译，`-ldflags="-s -w"` 瘦身，可选 `upx` 压缩，最后打 `.tar.gz`/`.zip`，输出到 `dist/`。
- `Makefile`：备用的简化编译（输出到 `bin/`，覆盖 linux/darwin/windows 的 amd64）。
- npm `prepublishOnly` 触发 `build.sh`，保证发布包内 `dist/` 最新。

## 6. 设计原则小结

- **关注点分离**：交互/编排（cmd）与逻辑（config/internal）解耦。
- **复用外部成熟工具**：证书生成交给 `openssl`，传输用标准 SSH/SFTP 库。
- **数据本地化**：所有状态集中在 `~/.config/openssl/`，无数据库、无服务端。
- **跨平台单源码**：一份 Go 源码交叉编译，Node 层仅做分发与调度。
