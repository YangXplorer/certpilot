# Git 分支与提交规范（Gitflow + Conventional Commits）

本项目采用 **标准 Gitflow** 分支模型，配合 **Conventional Commits** 提交信息规范。
约束通过三层落地：本地 git hooks（强制）、GitHub Actions CI（PR 校验）、`/gitflow` skill（辅助）。

## 1. 分支模型

### 长期分支

| 分支 | 用途 | 说明 |
|------|------|------|
| `main` | 生产发布 | 永远可发布；每次合并对应一个 release/hotfix，建议打 tag |
| `develop` | 集成 | 所有功能合并的目标分支，下一个版本的最新状态 |

> `main` 与 `develop` **不允许直接提交**（pre-commit hook 拦截），只能通过合并更新。

### 短期分支

| 前缀 | 从哪里切 | 合并回 | 用途 |
|------|----------|--------|------|
| `feature/*` | `develop` | `develop` | 新功能 |
| `bugfix/*` | `develop` | `develop` | 非紧急缺陷修复 |
| `release/*` | `develop` | `main` + `develop` | 发布准备（冻结、测试、改版本号） |
| `hotfix/*` | `main` | `main` + `develop` | 生产紧急修复 |
| `support/*` | `main` | — | 旧版本长期维护（可选） |

### 分支命名

- 全小写，用 `/` 分隔前缀，用 `-` 连接词，可含数字、`.`、`_`。
- 推荐带 issue 号：`feature/123-ssh-knownhosts`、`hotfix/4.0.1-key-permission`。
- 正则（hook/CI 使用）：
  ```
  ^(main|develop)$|^(feature|release|hotfix|bugfix|support)/[a-z0-9._/-]+$
  ```

## 2. Conventional Commits 提交规范

格式：

```
<type>(<scope>): <subject>

<body 可选>

<footer 可选>
```

### type（必填）

| type | 含义 |
|------|------|
| `feat` | 新功能 |
| `fix` | 缺陷修复 |
| `docs` | 仅文档 |
| `style` | 不影响逻辑的格式（空格、分号等） |
| `refactor` | 重构（非功能、非修复） |
| `perf` | 性能优化 |
| `test` | 测试相关 |
| `build` | 构建系统 / 外部依赖（go.mod、build.sh、npm） |
| `ci` | CI 配置（GitHub Actions 等） |
| `chore` | 杂项（不属于以上） |
| `revert` | 回滚某次提交 |

### 规则

- `scope` 可选，小写，建议用模块名：`deploy`、`generate`、`ssh`、`config`、`domain`。
- `subject` 用祈使句、首字母小写、结尾不加句号。
- 破坏性变更：在 type/scope 后加 `!`（如 `feat(deploy)!: ...`），并在 footer 写 `BREAKING CHANGE: ...`。
- 首行（header）建议 ≤ 72 字符。

### 示例

```
feat(deploy): add nginx config validation before reload
fix(ssh): expand ~ in IdentityFile path
docs: add gitflow contribution guide
refactor(generate)!: switch default key size to 4096

BREAKING CHANGE: new CSRs now use RSA-4096 instead of RSA-2048.
```

## 3. 典型流程

### 开发新功能

```bash
git switch develop && git pull
git switch -c feature/123-knownhosts develop
# ... 编码、提交（遵循 Conventional Commits）...
git push -u origin feature/123-knownhosts
# 在 GitHub 开 PR：feature/* -> develop
```

### 发布版本

```bash
git switch -c release/4.1.0 develop
# 改版本号(package.json / root.go)、回归测试、改 bug
git push -u origin release/4.1.0
# PR: release/4.1.0 -> main，合并后打 tag v4.1.0
# 再将 release/4.1.0（或 main）回合到 develop
```

### 紧急修复

```bash
git switch -c hotfix/4.0.1-key-perm main
# 修复并提交
git push -u origin hotfix/4.0.1-key-perm
# PR: hotfix/* -> main（打 tag），并回合到 develop
```

## 4. 约束如何强制

| 层 | 工具 | 校验内容 |
|----|------|----------|
| 本地 | `.githooks/pre-commit` | 禁止在 `main`/`develop` 直接提交 |
| 本地 | `.githooks/commit-msg` | 提交信息符合 Conventional Commits |
| 本地 | `.githooks/pre-push` | 分支命名合法；直推 `main` 时告警 |
| 远端 | `.github/workflows/gitflow.yml` | PR 源分支命名、目标分支正确、所有提交合规 |
| 辅助 | `.claude/skills/gitflow` | 让 Claude Code 按本规范创建分支/提交/PR |

### 启用本地 hooks

仓库的 hooks 存放在版本化目录 `.githooks/`，需一次性指向它：

```bash
make hooks            # 等价于 git config core.hooksPath .githooks
# 或手动：
git config core.hooksPath .githooks
```

绕过（仅紧急、不推荐）：`git commit --no-verify` / `git push --no-verify`。

## 5. PR 与目标分支约束（CI 强制）

| 源分支 | 允许的目标 |
|--------|-----------|
| `feature/*`、`bugfix/*` | `develop` |
| `release/*`、`hotfix/*` | `main` 或 `develop` |

不符合的 PR 会被 CI 标红阻断。
