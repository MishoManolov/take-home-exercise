---
applyTo: '**/dbt/**'
---

# dbt Instructions

- **Use `ref()` for model references**: Always use `{{ ref('model_name') }}` instead of hardcoded table names to maintain dependencies and enable dbt's lineage tracking.
- **Require schema.yml for every model**: Every model must have a corresponding entry in `schema.yml` with a description, column descriptions, and tests to ensure documentation and data quality.
- **Prefer CTEs over subqueries**: Structure complex queries using Common Table Expressions (WITH clauses) for readability and maintainability, avoiding nested subqueries.
- **Use custom macros for safe operations**: Employ macros like `safe_divide` for arithmetic that could divide by zero, preventing runtime errors in production.
- **Follow naming conventions**: Prefix report models with `rpt_` and use descriptive names; ensure seed files match model expectations for accurate data loading.
