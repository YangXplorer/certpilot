# 命令设计规格

本文档描述各命令的行为规格、flag 与边界处理，对应 `src/cmd/` 下的实现。

## 全局

- 根命令 `certpilot`（`root.go`），`Version` 取自 `version` 变量。
- 启动时 `Execute()` 先调用 `config.InitConfig()`，确保配置目录与文件就绪（首次运行触发向导）。
- 默认关闭 cobra 自带的 completion 子命令。

---

## `certpilot new`（别名 `generate`）

生成 CSR 与私钥。实现：`generate.go`。

### Flags

| Flag | 短 | 默认 | 说明 |
|------|----|------|------|
| `--cn` | `-c` | — | Common Name |
| `--email` | `-e` | — | 证书 email |
| `--country` | | 取自 conf | 国家码 C |
| `--state` | | 取自 conf | 省/州 ST |
| `--locality` | | 取自 conf | 城市 L |
| `--org` | `-o` | 取自 conf | 组织 O |
| `--ou` | | 取自 conf | 部门 OU |
| `--output` | `-d` | `~/.config/openssl/` | 输出目录 |
| `--key-size` | | `2048` | RSA 位数 |
| `--no-interactive` | | `false` | 非交互模式 |

### 行为

1. `InitPaths()` 取路径；若指定 `--output` 则替换 configDir 并 `MkdirAll`。
2. 组织信息 flag 为空时，从 `openssl.conf`（`ReadConfigValues`）回填。
3. **模式判定**：`--no-interactive` 为真，或 `--cn` 与 `--email` 同时给出 → 非交互。
   - 非交互：缺 `--cn`/`--email` 则报错并打印帮助；校验 email 格式；新 CN 追加进 `cn.txt`。
   - 交互：从 `cn.txt` 下拉选择（含“Add new CN”入口可追加），再输入 email（实时正则校验）。
4. 打印待生成信息摘要。
5. 在 `<configDir>/<清洗后CN>/` 下定义 `key.pem`、`<CN>.csr`、`cert.pem`、`ca.pem`。
6. 若 `key.pem` 已存在且交互模式，提示 `(y/N)` 确认覆盖。
7. 执行 `openssl req -new -newkey rsa:<key-size> -nodes -keyout key.pem -out <CN>.csr -subj <subj> -config openssl.conf`。
8. 创建空 `cert.pem`、`ca.pem` 占位；打印结果与查看 CSR 的命令。

### 边界

- `cn.txt` 为空且交互模式 → 提示先添加 CN 后返回。
- `openssl` 执行失败 → 打印 stderr 输出。

---

## `certpilot deploy`

通过 SSH 部署证书。实现：`deploy.go`。

### Flags

| Flag | 短 | 默认 | 说明 |
|------|----|------|------|
| `--host` | `-H` | 交互选择 | SSH 配置中的主机名 |
| `--ssh-config` | | `~/.ssh/config` | SSH 配置文件路径 |
| `--domain` | `-d` | 交互选择 | 域名 |
| `--cert-dir` | | `~/.config/openssl/<domain>/` | 本地证书目录 |
| `--server` | `-s` | `httpd` | 服务器类型：`httpd`/`nginx`/`apache2` |
| `--ca-path` | | 默认远程路径 | 远程 CA 路径 |
| `--crt-path` | | 默认远程路径 | 远程证书路径 |
| `--key-path` | | 默认远程路径 | 远程私钥路径 |
| `--skip-validate` | | `false` | 跳过配置校验 |
| `--skip-reload` | | `false` | 跳过服务重载 |

### 行为

1. `ParseSSHConfig()` 解析主机；`--host` 为空时从主机列表交互选择。
2. `--domain` 为空时，从 `~/.config/openssl/` 下“含完整证书文件”的子目录交互选择。
3. `--cert-dir` 缺省为 `~/.config/openssl/<domain>/`。
4. 组装远程路径：默认 `getRemotePath` 拼为 `/etc/httpd/conf/ssl.{ca,crt,key}/<domain>.{ca,crt,key}`，被 `--*-path` 覆盖。
5. 交互模式下打印部署摘要并 `IsConfirm` 确认。
6. `NewSSHClient` 建连 → `DeploySSLCertificates`（备份+上传）。
7. 非 `--skip-validate`：`ValidateSSLConfig`（`<server> -t`）。
8. 非 `--skip-reload`：`ReloadWebServer`（`systemctl reload`，回退 `service`）。

### 远程路径默认值

`getRemotePath(custom, defaultDir, domain, ext)`：custom 非空直接用，否则 `defaultDir/<domain><ext>`。
默认 dir 为 `/etc/httpd/conf/ssl.ca`、`.../ssl.crt`、`.../ssl.key`，扩展名 `.ca`、`.crt`、`.key`。

### 边界

- SSH 配置无主机 / 无证书目录 → 提示并返回。
- 指定的 `--host` 不在配置中 → 列出可用主机后返回。
- 校验或重载失败 → 提示手动处理并返回（不回滚）。

---

## `certpilot domain`

CN 清单管理。父命令 `domain.go`，子命令分散在 `domain_*.go`。

| 子命令 | 行为 |
|--------|------|
| `list` | 列出 `cn.txt` 全部 CN，并标注各 CN 目录下已有的文件类型 `[KEY, CSR, CRT]`（新/旧格式均检测） |
| `add <domain>` | 若不存在则追加进 `cn.txt`，已存在则提示 |
| `remove <domain>` | 从 `cn.txt` 移除，未找到则提示 |
| `search <keyword>` | 大小写不敏感子串匹配，列出命中的 CN |

`add`/`remove`/`search` 均要求恰好 1 个参数（`cobra.ExactArgs(1)`）。

---

## `certpilot config`

配置管理。实现：`config.go`。

| 子命令 | 行为 |
|--------|------|
| `show` | 打印配置目录、文件路径及 `openssl.conf` 全文 |
| `edit` | 调 `EnsureFileWithContent(true)` 交互编辑（主要用于追加 CN） |
| `reset` | `(y/N)` 确认后删除整个 `~/.config/openssl/`，再 `InitConfig()` 重跑向导 |

> `reset` 会删除**所有**域名子目录与证书文件，属破坏性操作，需谨慎。

---

## 首次运行向导

`config.InitConfig()` → `ensureConfigFile()`：当 `openssl.conf` 不存在时，依次必填 C、ST、L、O、OU（`promptRequired` 直到非空），写入标准 `[ req ]` / `[ req_distinguished_name ]` 模板。随后 `EnsureFileWithContent` 引导录入 CN（输入 `END` 结束）。
