# 贡献指南

感谢参与 certpilot！本项目采用 **Gitflow** 分支模型与 **Conventional Commits** 提交规范，完整说明见 [`docs/gitflow.md`](docs/gitflow.md)。

## 快速开始

```bash
# 1. 克隆并启用本地 git hooks（一次性）
git clone git@github.com:YangXplorer/certpilot.git
cd certpilot
make hooks            # = git config core.hooksPath .githooks

# 2. 从 develop 切出功能分支
git switch develop && git pull
git switch -c feature/<issue号>-<简述> develop

# 3. 开发、提交（遵循 Conventional Commits）
go run src/main.go new          # 本地运行
git commit -m "feat(deploy): add nginx reload support"

# 4. 推送并开 PR（目标分支：develop）
git push -u origin feature/<issue号>-<简述>
```

## 必须遵守的约束

1. **不要直接在 `main` / `develop` 上提交** —— 本地 `pre-commit` 钩子会拦截。
2. **提交信息遵循 Conventional Commits** —— `commit-msg` 钩子会校验：
   `<type>(<scope>): <subject>`，type 取 `feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert`。
3. **分支命名合法** —— `feature/*`、`bugfix/*`、`release/*`、`hotfix/*`、`support/*`；`pre-push` 钩子与 CI 都会校验。
4. **PR 目标分支正确** —— `feature/*`、`bugfix/*` → `develop`；`release/*`、`hotfix/*` → `main`（或 `develop`）。CI 强制。

## 构建与测试

```bash
go build -o certpilot src/main.go    # 单平台编译
./build.sh                            # 多平台交叉编译（产出 dist/）
make hooks                            # 启用 git hooks
```

## 提交类型速查

| type | 用途 | 示例 |
|------|------|------|
| `feat` | 新功能 | `feat(generate): add --san flag` |
| `fix` | 修复 | `fix(ssh): expand ~ in IdentityFile` |
| `docs` | 文档 | `docs: update deploy guide` |
| `refactor` | 重构 | `refactor(internal): extract path helper` |
| `build`/`ci`/`chore` | 工程 | `ci: add gitflow workflow` |

破坏性变更在 type 后加 `!` 并在正文写 `BREAKING CHANGE:`。

> 详细分支流程、发布与热修复步骤见 [`docs/gitflow.md`](docs/gitflow.md)。
