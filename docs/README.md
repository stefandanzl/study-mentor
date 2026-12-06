# Study Mentor — Documentation

This folder contains all documentation for the **study-mentor** project (PocketBase + Go backend, SvelteKit static SPA frontend).

## Structure

| Folder | Purpose |
|--------|---------|
| `requirements/functional/` | Functional requirements (`001-<topic>.md`) |
| `requirements/non-functional/` | Non-functional requirements (performance, security, ...) |
| `requirements/user-stories/` | User stories (`001-as-a-<role>.md`) |
| `development/architecture/` | Architecture Decision Records (`ADR-<n>-<topic>.md`) |
| `development/` | Setup guide, coding standards |
| `api/` | PocketBase collections / API reference |
| `design/` | UI/UX, Tailwind config |

## Conventions

- Everything **lowercase**, words separated by **hyphens**, always `.md`.
- Requirements numbered with **leading zeros**: `001-…`, `002-…`
- See `development/git-workflow.md` for commit & branch rules.

## Where to start

- New to the project? → `development/setup.md`
- Understand the stack? → `development/architecture/ADR-001-pocketbase-backend.md`
- Next feature? → `requirements/functional/001-user-authentication.md`