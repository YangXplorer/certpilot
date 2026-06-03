# SSH 部署设计

本文档描述 `certpilot deploy` 背后的 SSH/SFTP 连接、证书上传、配置校验与服务重载设计，对应 `src/internal/ssh.go` 与 `src/internal/deploy.go`。

## 1. SSH 配置解析

`ParseSSHConfig(configPath)` 以行扫描方式解析 `~/.ssh/config`：

- 跳过空行与 `#` 注释。
- 识别 `Host` / `HostName` / `User` / `Port` / `IdentityFile`（大小写不敏感）。
- 每遇到新的 `Host` 即提交上一个块，`Port` 默认 `22`，`IdentityFile` 支持 `~/` 展开。
- 返回 `map[host]*SSHConfig`。

> 仅支持上述 5 个字段，不解析 `Match`、`ProxyJump`、通配 `Host *` 等高级语义。

## 2. 建立连接

`NewSSHClient(config)`：

1. 读取 `IdentityFile` 私钥并 `ssh.ParsePrivateKey`（**不支持加密私钥的口令交互**）。
2. 构造 `ssh.ClientConfig`，认证方式为 `PublicKeys(signer)`。
3. **主机指纹**：当前使用 `ssh.InsecureIgnoreHostKey()`——不校验远程主机指纹。
   - 风险：中间人攻击。加固方向：改用 `knownhosts.New("~/.ssh/known_hosts")` 作为 `HostKeyCallback`。
4. `ssh.Dial("tcp", host:port)` 后在其上创建 `sftp.NewClient`，封装为 `SSHClient`（持有 ssh + sftp 两个客户端）。

`Close()` 同时关闭 sftp 与 ssh。

## 3. 证书上传流程

`DeploySSLCertificates(client, deployment, localCertDir, domain)`：

### 3.1 文件格式探测

- **新格式（首选）**：`ca.pem`、`cert.pem`、`key.pem`。
- **旧格式（兼容）**：`<域名>.ca`、`<域名>.crt`、`<域名>.key`。
- 若新格式任一文件缺失，则整体回退旧格式，并打印迁移告警。

### 3.2 单文件上传（`UploadFile`）

对每个证书文件：

```
1. 备份远程旧文件:  sudo cp <remote> <remote>.backup   (失败仅告警, 旧文件可能不存在)
2. 本地读入内容
3. SFTP 写入临时文件:  /tmp/temp_cert_<pid>_<纳秒>
4. 创建远程目录:    sudo mkdir -p <dir>
5. 移动到目标:      sudo mv /tmp/... <remote>
6. 设置权限:        sudo chmod 644 <remote>
                   私钥(含 .key 或 key.pem) → sudo chmod 600
```

**为什么先写 `/tmp` 再 `sudo mv`**：SFTP 以普通用户身份连接，通常无法直接写入 `/etc/...` 等特权目录；先写用户可写的 `/tmp`，再用 `sudo mv` 落位，兼顾权限与可靠性。临时文件名带 PID 与纳秒时间戳避免并发冲突；`mv` 失败时清理临时文件。

> 所有远程路径在执行前会把 `\` 统一替换为 `/`，以兼容 Windows 本地环境拼出的路径。

## 4. 配置校验

`ValidateSSLConfig(client, serverType)` 按类型分派校验命令：

| serverType | 校验命令 |
|------------|----------|
| `httpd` / `apache` | `sudo httpd -t` |
| `nginx` | `sudo nginx -t` |
| `apache2` | `sudo apache2ctl -t` |

校验命令返回非零时，若输出包含 `syntax ok` 或 `test is successful` 仍视为通过（部分工具把成功信息打到 stderr 并返回非零）。`--skip-validate` 可跳过此步。

## 5. 服务重载

`ReloadWebServer(client, serverType)`：

| serverType | 重载命令 |
|------------|----------|
| `httpd` / `apache` | `sudo systemctl reload httpd \|\| sudo service httpd reload` |
| `nginx` | `sudo systemctl reload nginx \|\| sudo service nginx reload` |
| `apache2` | `sudo systemctl reload apache2 \|\| sudo service apache2 reload` |

优先 `systemctl`，失败回退 `service`，兼容不同 init 系统。`--skip-reload` 可跳过。

## 6. 命令执行

`ExecuteCommand(command)`：为每条命令新建一个 SSH session，`CombinedOutput` 收集 stdout+stderr，返回输出与错误。命令中的 `\` 同样会替换为 `/`。

## 7. 对远程主机的前置要求

- SSH 用户可通过 `IdentityFile` 免密登录；私钥未加密。
- SSH 用户具备 `sudo` 权限（用于 `mkdir`/`mv`/`chmod`/`cp` 及 `-t`/`reload`），且最好免交互（NOPASSWD），否则 sudo 口令提示无法在本工具内输入。
- 目标 Web 服务器为 `httpd`/`nginx`/`apache2` 之一。

## 8. 失败与回滚

- 上传前已对旧证书做 `.backup` 备份，可手动回滚。
- 校验或重载失败时，工具打印错误并提示手动处理，**不自动回滚**已上传的证书。
- 设计上的改进空间：校验失败时自动从 `.backup` 还原并重载。

## 9. 安全清单

- [ ] 主机指纹校验（当前缺失，使用 `InsecureIgnoreHostKey`）
- [x] 私钥远程权限 600
- [x] 旧证书上传前自动备份
- [ ] 加密私钥口令支持（当前不支持）
- [ ] sudo 权限最小化（部署方需自行约束）
