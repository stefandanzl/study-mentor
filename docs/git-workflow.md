# Git Workflow & Commit Conventions

## Commit Message Format

We use **Conventional Commits**:

`<type>(<scope>): <subject>`

### Allowed Types

| Type | Description | Example |
|------|-------------|---------|
| `feat` | New feature | `feat(auth): add login page` |
| `fix` | Bug fix | `fix(db): resolve migration error` |
| `docs` | Documentation | `docs(readme): update quickstart` |
| `chore` | Build/tools/deps | `chore(deps): update Tailwind` |

### Subject
- Imperative mood ("add", not "added")
- Max 50 characters
- Lowercase, no trailing period

## Branch Naming

| Type | Pattern | Example |
|------|---------|---------|
| Feature | `feature/<name>` | `feature/user-auth` |
| Bugfix | `bugfix/<name>` | `bugfix/pb-migration-error` |
| Hotfix | `hotfix/<name>` | `hotfix/critical-security` |

### Rules
- Lowercase only
- Hyphens as separators
- No spaces, no camelCase

## Commit Interval

- After a logical, completed unit of work
- Before switching tasks
- At least once per day
- Before merging into `main`

## Documentation Commits

- Requirement change: `docs(requirements): update REQ-001`
- New ADR: `docs(architecture): add ADR-001 pocketbase backend`
