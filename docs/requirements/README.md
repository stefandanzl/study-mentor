# StudyMentor App

A study companion application.

## Repository Structure

```
studymentor/
├── dbml/           # Database schema files (DBML format)
├── specs/          # Markdown implementation prompts & specifications
├── .gitignore
└── README.md
```

## DBML (Database Markup Language)

The `dbml/` directory stores database schema definitions using [DBML](https://dbml.dbdiagram.io/) — a simple DSL for defining database structures that can be visualized at [dbdiagram.io](https://dbdiagram.io/).

Example `dbml/schema.dbml`:
```dbml
Table users {
  id integer [primary key]
  email varchar [unique, not null]
  name varchar
  created_at timestamp [default: `now()`]
}

Table topics {
  id integer [primary key]
  user_id integer [ref: > users.id]
  title varchar [not null]
  description text
}
```

## Specifications (`specs/`)

The `specs/` directory holds markdown files with implementation prompts — detailed specifications for features, components, or tasks that guide implementation (whether by humans or AI).

### Suggested naming conventions
- `feature-<name>.md` — feature specifications
- `prompt-<name>.md` — implementation prompts for AI-assisted development
- `adr-<number>-<title>.md` — Architecture Decision Records

## Getting Started

1. Define your database schema in `dbml/schema.dbml`
2. Create implementation prompts in `specs/`
3. Start building!