# AI Instruction Files — Task E

## What are instruction files?

Many AI coding assistants (GitHub Copilot, Cursor, Windsurf, etc.) support project-level instruction files that guide their behavior. These files use a simple convention:

1. **YAML front matter** with an `applyTo` glob that scopes when the rules activate
2. **Markdown body** with rules, conventions, and context the AI should follow

Example from a real project:

```markdown
---
applyTo: '**/dbt/**'
---

# dbt Rules

- Use `ref()` instead of hardcoded table names
- Every model must have a `schema.yml` entry with a description
- Use CTEs, never subqueries
```

The `applyTo` glob controls which files trigger the instructions:
- `'**'` → all files in the repo
- `'**/dbt/**'` → only files under any `dbt/` directory
- `'**/python/**'` → only files under any `python/` directory

## Your task

Fill in the two stub files in this directory:

1. **`general.instructions.md`** — Rules that apply to ALL files in this repo. Think about: coding conventions, data handling, what the AI should never do, project-specific context.

2. **`dbt.instructions.md`** — Rules specific to dbt development. Think about: what you learned from working with this codebase, patterns you'd want an AI to follow, gotchas you'd want it to avoid.

Write rules that reflect what you learned during the exercise. We're looking for specificity — not generic advice like "write clean code," but concrete rules grounded in this codebase.

Explain your rationale for each rule in `DECISIONS.md` under "AI Instruction Rationale."
