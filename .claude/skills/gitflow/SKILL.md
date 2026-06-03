---
name: gitflow
description: Enforce this project's Gitflow + Conventional Commits workflow when creating branches, committing, or opening PRs. Use whenever the user asks to commit, push, branch, release, hotfix, or open a pull request in the certpilot repo so that local hooks and CI both pass.
---

# Gitflow workflow assistant

This project uses **standard Gitflow** branching plus **Conventional Commits**. The full
spec is in `docs/gitflow.md`. Local git hooks (`.githooks/`) and the GitHub Actions workflow
(`.github/workflows/gitflow.yml`) enforce these rules — follow them so commits/pushes/PRs are not rejected.

## Hard rules

1. **Never commit directly on `main` or `develop`.** The `pre-commit` hook blocks it.
   Always work on a short-lived branch.
2. **Every commit subject must be a Conventional Commit:**
   `<type>(<scope>): <subject>` where type ∈ `feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert`.
   The `commit-msg` hook validates this. Subject: imperative, lowercase, no trailing period.
3. **Branch names must match:** `feature/*`, `bugfix/*`, `release/*`, `hotfix/*`, `support/*`
   (or the long-lived `main`/`develop`). The `pre-push` hook and CI validate this.
4. **PR target branch:** `feature/*` & `bugfix/*` → `develop`; `release/*` & `hotfix/*` → `main` (or `develop`).

## Before doing anything

- Ensure hooks are enabled: `git config core.hooksPath` should print `.githooks`.
  If not, run `make hooks` (i.e. `git config core.hooksPath .githooks`).
- Check the current branch with `git branch --show-current`.

## Choosing the branch

| Task | Branch from | Branch name | PR target |
|------|-------------|-------------|-----------|
| New feature | `develop` | `feature/<issue>-<slug>` | `develop` |
| Non-urgent bug | `develop` | `bugfix/<issue>-<slug>` | `develop` |
| Release prep | `develop` | `release/<version>` | `main` (+ back-merge `develop`) |
| Production hotfix | `main` | `hotfix/<version>-<slug>` | `main` (+ back-merge `develop`) |

If `develop` does not exist yet, create it from `main` first: `git switch -c develop main && git push -u origin develop`.

## Standard procedure

```bash
git switch develop && git pull              # or `main` for hotfix
git switch -c feature/<issue>-<slug> develop
# ... make changes ...
git add -A
git commit -m "feat(<scope>): <imperative subject>"
git push -u origin feature/<issue>-<slug>
gh pr create --base develop --head feature/<issue>-<slug> \
  --title "feat(<scope>): <subject>" --body "<what & why>"
```

## Tips

- Prefer several small, typed commits over one mixed commit (`docs:` separate from `feat:`).
- Breaking change: add `!` after type/scope and a `BREAKING CHANGE:` footer.
- Only suggest `--no-verify` if the user explicitly wants to bypass and understands the risk.
- When ending git commit messages in this repo, keep the project's Co-Authored-By trailer convention.
