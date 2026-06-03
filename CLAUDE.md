# CLAUDE.md

本文件为 Claude Code（claude.com/claude-code）在本仓库中工作时提供指引。

## 项目概述

**certpilot** 是一个用于管理 SSL 证书的命令行工具。它解决了证书运维中两个高频且繁琐的环节：

1. **生成 CSR（证书签名请求）和私钥** —— 基于 OpenSSL，支持交互式和非交互式两种模式。
2. **通过 SSH 部署证书到远程服务器** —— 自动备份旧证书、上传新证书、校验 Web 服务器配置并热重载。

此外还提供域名（Common Name）管理和组织信息配置管理功能。

- 核心实现语言：**Go**（CLI 主体）
- 分发方式：通过 **npm** 全局安装，npm 包内置各平台预编译二进制，由 Node.js 包装脚本按平台选择并执行对应二进制。
- 作者 / 维护：BRIDGE CO.,LTD.（仓库 `YangXplorer/certpilot`）
- 许可证：MIT

> 历史沿革：本项目曾命名为 `make-csr-cli`（v2.x）、`certctl`（v3.0），现已重命名为 `certpilot`。README 中保留了从 v2.x 的迁移对照表。

## 仓库结构

```
certpilot/
├── src/                      # Go 源码（CLI 主体）
│   ├── main.go               # 入口，调用 cmd.Execute()
│   ├── cmd/                  # cobra 命令定义层
│   │   ├── root.go           # 根命令、全局 flag、辅助函数
│   │   ├── generate.go       # `certpilot new` —— 生成 CSR + 私钥
│   │   ├── deploy.go         # `certpilot deploy` —— SSH 部署证书
│   │   ├── config.go         # `certpilot config` —— show/edit/reset
│   │   ├── domain.go         # `certpilot domain` 父命令
│   │   ├── domain_add.go     # `domain add`
│   │   ├── domain_list.go    # `domain list`
│   │   ├── domain_remove.go  # `domain remove`
│   │   └── domain_search.go  # `domain search`
│   ├── config/
│   │   └── config.go         # 配置路径、首次运行向导、cn.txt 与 openssl.conf 管理
│   └── internal/             # 不对外暴露的实现细节
│       ├── ssh.go            # SSH 配置解析、SSH/SFTP 客户端、上传/备份/执行命令
│       ├── deploy.go         # 证书部署、配置校验、服务重载、文件名清洗
│       ├── common_names.go   # 从 cn.txt 读取 CN 列表
│       └── user_input.go     # 带默认值的标准输入读取
├── lib/                      # npm 包装层（Node.js）
│   ├── index.js              # bin 入口：按平台选 dist 二进制并 spawn 执行
│   └── install.js            # postinstall：校验/选择平台二进制并赋可执行权限
├── dist/                     # 预编译二进制及压缩包（由 build.sh 产出，随 npm 包发布）
├── build.sh                  # 多平台交叉编译 + 压缩 + 打包脚本
├── Makefile                  # 简化的多平台编译目标（备用）
├── package.json              # npm 包定义
├── go.mod / go.sum           # Go 模块依赖
├── README.md                 # 面向用户的使用文档
└── docs/                     # 设计文档（见下）
```

## 架构与分层

代码遵循清晰的三层结构：

- **`cmd/`（命令层）**：用 [cobra](https://github.com/spf13/cobra) 定义命令、flag 和交互流程（用 [promptui](https://github.com/manifoldco/promptui) 做选择/输入）。只负责编排，不放核心逻辑。
- **`config/`（配置层）**：负责配置目录/文件路径解析、首次运行向导、`openssl.conf` 与 `cn.txt` 的读写。
- **`internal/`（实现层）**：SSH/SFTP、证书部署、文件名清洗等纯逻辑，被 `cmd` 和 `config` 调用。

> Go module 名为 `certpilot`，因此包导入路径形如 `certpilot/src/cmd`、`certpilot/src/internal`。修改导入路径或重命名 module 时需同步更新所有引用。

## 关键约定与数据位置

- **配置目录**：`~/.config/openssl/`
  - `openssl.conf` —— OpenSSL 配置（含 C/ST/L/O/OU 组织默认值），首次运行通过向导生成。
  - `cn.txt` —— 已保存的 Common Name 列表，每行一个。
- **每个域名一个子目录**：`~/.config/openssl/<域名>/`
  - 新格式（首选）：`key.pem`（私钥）、`<域名>.csr`、`cert.pem`、`ca.pem`。
  - 旧格式（兼容，部署时仍支持但会告警）：`<域名>.key`、`<域名>.crt`、`<域名>.ca`。
- **文件名清洗**：CN 中的 `/ \ : * ? " < > |` 和空格会被 `internal.SanitizeFileName` 替换为 `_` 作为目录名。
- **文件权限**：私钥本地与远程均应为 `600`，证书为 `644`。部署时按文件名（含 `.key` 或 `key.pem`）自动判定远程权限。

## 命令一览

| 命令 | 说明 |
|------|------|
| `certpilot new`（别名 `generate`） | 生成 CSR 和私钥，交互或非交互 |
| `certpilot deploy` | 通过 SSH 部署证书，备份+上传+校验+重载 |
| `certpilot domain list/add/remove/search` | 管理 CN 列表 |
| `certpilot config show/edit/reset` | 查看/编辑/重置配置 |

详细 flag 见 `README.md` 或 `docs/` 中的设计文档。

## 开发与构建

```bash
# 直接运行（开发）
go run src/main.go new

# 本地编译单平台
go build -o certpilot src/main.go

# 多平台交叉编译 + 压缩 + 打包（产出到 dist/）
./build.sh            # 或 npm run build

# Makefile（备用，产出到 bin/）
make
```

- Go 版本：见 `go.mod`（当前 `go 1.23.0`）。
- `build.sh` 会读取 `src/cmd/root.go` 中的 `version` 变量作为版本号，并对 5 个目标平台（darwin/linux 的 amd64+arm64、windows/amd64）编译；若安装了 `upx` 会进一步压缩。
- npm 发布前 `prepublishOnly` 会自动执行 `build.sh`，确保 `dist/` 为最新。

## npm 分发机制

`package.json` 的 `bin.certpilot` 指向 `lib/index.js`：

1. `lib/install.js`（postinstall）按 `process.platform`/`process.arch` 选出对应的 `dist/certpilot-<os>-<arch>[.exe]`，校验存在性并赋 `0755`。
2. `lib/index.js` 在运行时同样按平台拼出二进制名，`spawn` 执行并透传参数与退出码。

> 因此 npm 包**必须包含 `dist/` 目录**（已在 `package.json` 的 `files` 中声明）。新增目标平台时需同时更新 `build.sh`、`lib/index.js`、`lib/install.js` 三处的平台列表。

## 注意事项 / 已知约束

- **SSH 主机密钥校验**：`internal/ssh.go` 中使用 `ssh.InsecureIgnoreHostKey()`，**不校验**远程主机指纹。这在受信网络/已知主机场景下可用，但存在中间人风险——如需加固应改为 `knownhosts` 校验。
- **部署依赖 sudo**：远程上传通过先写 `/tmp` 再 `sudo mv` 到目标路径，并用 `sudo mkdir/chmod`；目标服务器需允许 SSH 用户免密或可交互 sudo。
- **校验/重载命令**：按 `--server` 类型分派（`httpd`/`apache`、`nginx`、`apache2`），分别执行 `-t` 校验与 `systemctl reload`（回退到 `service ... reload`）。
- **私钥读取**：部署使用 SSH 配置中的 `IdentityFile`（支持 `~` 展开）；不支持加密私钥的口令交互。
- `src/cmd/root.go`、`config/config.go` 中仍有部分中文注释，保持与既有风格一致即可。

## Git 工作流（强制约束）

本项目采用 **标准 Gitflow + Conventional Commits**，规则见 `docs/gitflow.md`，并由 git hooks 与 CI 强制。**在本仓库执行任何 git 操作时务必遵守**：

- **禁止直接在 `main` / `develop` 提交**：从 `develop` 切 `feature/*`、`bugfix/*`；从 `main` 切 `hotfix/*`。`develop` 不存在时先 `git switch -c develop main` 并推送。
- **提交信息须符合 Conventional Commits**：`<type>(<scope>): <subject>`，type ∈ `feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert`，subject 用祈使句、小写、不加句号。
- **分支命名**：`feature/*`、`bugfix/*`、`release/*`、`hotfix/*`、`support/*`。
- **PR 目标分支**：`feature/*`、`bugfix/*` → `develop`；`release/*`、`hotfix/*` → `main`（或 `develop`）。
- **启用本地 hooks**：`make hooks`（即 `git config core.hooksPath .githooks`）。强制层：`.githooks/{pre-commit,commit-msg,pre-push}` + `.github/workflows/gitflow.yml`。
- 辅助 skill：`.claude/skills/gitflow`（`/gitflow`）会按上述规范引导分支/提交/PR。

## 文档

设计相关文档位于 `docs/`：

- `docs/design.md` —— 总体设计书（架构、模块、数据流、关键决策）。
- `docs/architecture.md` —— 架构与分层细节、组件交互图。
- `docs/commands.md` —— 各命令的设计与行为规格。
- `docs/deployment.md` —— SSH 部署流程与远程操作设计。
- `docs/gitflow.md` —— Git 分支模型与提交规范（Gitflow + Conventional Commits）。
- `CONTRIBUTING.md` —— 贡献指南（快速上手与约束速查）。
