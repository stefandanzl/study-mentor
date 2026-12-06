# Code Standards

## File & Folder Naming

- **Lowercase only**
- **Hyphens** for separation
- No spaces, no underscores, no camelCase
- Example: `docs/development/setup.md`

## Components
- **PascalCase** for Svelte components
- Example: `UserProfile.svelte`

## Go (PocketBase)
- **PascalCase** for exported functions
- **camelCase** for unexported functions

## TypeScript / SvelteKit
- **camelCase** for variables and functions
- Strict mode enabled
- Max line length: 120 chars

## Quality
- TypeScript: `npm run check`
- Go: `go vet ./...`
- Prettier for TS/Svelte
- gofmt for Go