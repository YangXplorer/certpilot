# certpilot 设计书（总体）

> 版本：与 `src/cmd/root.go` 中 `version` 保持一致（当前 `0.0.1`）
> 状态：现行实现的设计说明（根据代码反推并整理）

## 1. 背景与目标

SSL/TLS 证书在签发与上线过程中存在大量重复、易错的人工操作：

- 用 `openssl req` 手敲一长串 `-subj` 参数生成 CSR，组织信息（C/ST/L/O/OU）每次重复填写且容易写错；
- 拿到 CA 签发的证书后，需要 `scp`/`rsync` 上传到服务器、备份旧证书、改权限、`nginx -t` 校验、`systemctl reload`，步骤多且容易遗漏。

**certpilot 的目标**是把上述流程收敛为两条命令（`new` 与 `deploy`），并辅以域名清单管理（`domain`）和组织信息配置（`config`），做到：

- **少记忆**：组织信息一次配置、长期复用；域名维护成清单，交互式选择。
- **更安全**：部署自动备份旧证书、私钥统一 `600` 权限、上线前先校验配置再热重载。
- **跨平台**：一份 Go 代码交叉编译到 macOS/Linux/Windows，通过 npm 一键安装。

## 2. 非目标

- 不内置 ACME / Let's Encrypt 自动签发（仅生成 CSR，签发交由外部 CA）。
- 不做证书到期监控、续期调度。
- 不管理证书链以外的 Web 服务器完整配置（仅做 `-t` 校验与 reload）。
- 不提供 GUI / Web 控制台。

## 3. 总体设计

### 3.1 技术选型

| 关注点 | 选型 | 理由 |
|--------|------|------|
| CLI 框架 | `spf13/cobra` | 子命令、flag、帮助文档成熟稳定 |
| 交互选择/输入 | `manifoldco/promptui` | 终端下拉选择、输入校验体验好 |
| 远程传输 | `golang.org/x/crypto/ssh` + `pkg/sftp` | 纯 Go，无需依赖系统 ssh/scp |
| 证书生成 | 调用系统 `openssl` 二进制 | 复用成熟实现，避免自研密码学 |
| 分发 | npm + 预编译二进制 | 面向前端/运维用户，`npm i -g` 最低门槛 |

### 3.2 分层架构

```
┌────────────────────────────────────────────────┐
│ lib/ (Node.js 包装层)                            │
│   index.js  →  选平台二进制并 spawn               │
└───────────────────────┬────────────────────────┘
                        │ 执行
┌───────────────────────▼────────────────────────┐
│ cmd/ (命令层, cobra + promptui)                  │
│   new / deploy / domain / config                 │
└──────────┬───────────────────────┬──────────────┘
           │                       │
┌──────────▼─────────┐   ┌─────────▼──────────────┐
│ config/ (配置层)    │   │ internal/ (实现层)       │
│  路径/向导/conf/cn   │   │  ssh / deploy / 工具函数  │
└────────────────────┘   └────────────────────────┘
                        │
              ┌─────────▼─────────┐
              │ 外部依赖            │
              │  openssl (本地)     │
              │  远程主机 (SSH/sudo) │
              └───────────────────┘
```

- **命令层**只做编排与交互，不放核心逻辑。
- **配置层**与**实现层**互不依赖命令层，便于复用与测试。
- 详细组件交互见 `architecture.md`。

## 4. 核心数据与目录约定

所有用户数据集中在 `~/.config/openssl/`：

```
~/.config/openssl/
├── openssl.conf            # OpenSSL 配置 + 组织默认值(C/ST/L/O/OU)
├── cn.txt                  # Common Name 清单, 每行一个
└── <域名>/                 # 每个域名一个子目录
    ├── key.pem             # 私钥 (权限 600)
    ├── <域名>.csr          # 证书签名请求
    ├── cert.pem            # 证书 (初始为空占位, 待 CA 签发后填入)
    └── ca.pem              # CA 链 (初始为空占位)
```

- 目录名由 CN 经 `SanitizeFileName` 清洗（特殊字符与空格 → `_`）。
- **新格式** `key.pem/cert.pem/ca.pem` 为首选；**旧格式** `<域名>.key/.crt/.ca` 在部署时兼容支持，但会打印迁移告警。

## 5. 关键流程

### 5.1 生成 CSR（`new`）

1. 初始化路径并确保 `openssl.conf`、`cn.txt` 存在（首次运行触发向导）。
2. 组织信息：flag 未指定时从 `openssl.conf` 读取默认值。
3. 选定 CN 与 email：
   - 非交互（`--no-interactive` 或同时给了 `--cn` 与 `--email`）：直接使用 flag，校验 email 格式，新 CN 追加进 `cn.txt`。
   - 交互：从 `cn.txt` 下拉选择（或新增），再输入并校验 email。
4. 拼接 `-subj`，在 `<域名>/` 下调用 `openssl req -new -newkey rsa:<key-size> -nodes` 生成 `key.pem` 与 `.csr`。
5. 创建空的 `cert.pem`、`ca.pem` 占位文件，提示后续步骤。

### 5.2 部署证书（`deploy`）

1. 解析 `~/.ssh/config`，得到主机清单。
2. 选定主机与域名（未给 flag 时交互选择）。
3. 组装远程路径（默认 `/etc/httpd/conf/ssl.{ca,crt,key}/<域名>.{ca,crt,key}`，可用 `--ca-path/--crt-path/--key-path` 覆盖）。
4. 交互确认后，建立 SSH+SFTP 连接。
5. 对每个证书文件：**先备份**远程旧文件（`.backup`）→ 上传到 `/tmp` → `sudo mv` 到目标 → `sudo chmod`（key 为 600，其余 644）。
6. `--skip-validate` 未设置时执行 `<server> -t` 校验配置。
7. `--skip-reload` 未设置时 `systemctl reload <server>`（回退 `service ... reload`）。

详细的远程操作设计见 `deployment.md`。

## 6. 关键设计决策与取舍

| 决策 | 取舍说明 |
|------|----------|
| 调用系统 `openssl` 而非 Go 原生密码学 | 复用成熟实现、行为与运维习惯一致；代价是依赖宿主机装有 `openssl`。 |
| 私钥用 `-nodes`（不加密） | 便于自动化部署，无需口令交互；私钥安全依赖文件权限（600）与主机访问控制。 |
| `ssh.InsecureIgnoreHostKey()` | 简化首次连接、避免 known_hosts 维护；**牺牲了主机指纹校验**，存在中间人风险（见“安全”）。 |
| 先写 `/tmp` 再 `sudo mv` | 兼顾“普通用户 SFTP 可写”与“目标目录需 root”的现实，避免直接 SFTP 写特权目录失败。 |
| 新/旧两套文件命名兼容 | 平滑从旧版本迁移，旧格式可部署但告警，引导用户迁移。 |
| npm + 预编译二进制分发 | 面向运维/前端用户降低安装门槛；代价是发布需交叉编译并随包携带 `dist/`。 |

## 7. 安全考量

- **私钥权限**：本地与远程私钥均应为 `600`；部署按文件名自动判定权限。
- **主机指纹**：当前不校验（`InsecureIgnoreHostKey`）。加固方向：改用 `knownhosts.New(...)` 校验 `~/.ssh/known_hosts`。
- **sudo 依赖**：远程操作大量使用 `sudo`，需控制 SSH 用户的 sudo 权限范围。
- **备份**：旧证书覆盖前会复制为 `*.backup`，便于回滚；但不做多版本归档。
- **email 校验**：通过正则校验基本格式，防止明显错误写入 subject。

## 8. 可扩展点

- 新增 Web 服务器类型：在 `internal/deploy.go` 的 `ReloadWebServer` 与 `ValidateSSLConfig` 的 `switch` 中增加分支。
- 新增目标平台：同步更新 `build.sh`、`lib/index.js`、`lib/install.js` 的平台列表。
- 主机指纹校验、加密私钥口令、ACME 自动签发可作为后续迭代方向。

## 9. 相关文档

- `architecture.md` —— 架构与组件交互细节
- `commands.md` —— 各命令的行为规格
- `deployment.md` —— SSH 部署与远程操作设计
