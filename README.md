# Acme SaaS Analytics — Data Engineering Exercise

## Context

Acme SaaS is a B2B software company with ~80 customers across multiple subscription tiers. The data engineering team maintains a pipeline that ingests telemetry from multiple source applications, transforms it with dbt, syncs report models to a target database for embedded dashboards, and exports data to S3 for downstream consumers.

You'll be working with a subset of this codebase. The exercise tests SQL transformation skills, data quality instincts, Python data engineering, basic Go literacy, and how you think about AI-assisted development.

**Time expectation:** ~2–2.5 hours

## Setup

### Prerequisites

| Tool | Version | Install |
|------|---------|---------|
| Python | 3.9+ | `brew install python` or [python.org](https://www.python.org/downloads/) |
| dbt-duckdb | 1.7+ | `pip install dbt-duckdb` |
| Go | 1.21+ | `brew install go` or [go.dev](https://go.dev/dl/) |
| pytest | 7+ | `pip install pytest` |

> **Why DuckDB?** The exercise uses [dbt-duckdb](https://github.com/duckdb/dbt-duckdb) so you can run everything locally without a cloud data warehouse. DuckDB is an in-process SQL engine — no server, no credentials. The `profiles.yml` is pre-configured.

### Quick Start

```bash
# From this directory (take-home-exercise/):

# 1. Install dbt adapter
pip install dbt-duckdb

# 2. Load seed data + run existing models
cd dbt
dbt seed --profiles-dir .
dbt run --profiles-dir .

# 3. Run existing data quality tests
dbt test --profiles-dir .

# 4. Run Python tests
cd ../python
pip install pytest
pytest tests/

# 5. Check Go compiles
cd ../go
go vet ./...
```

## Repository Structure

```
take-home-exercise/
├── .ai-instructions/             # ⬅ TASK E: Author AI instruction files
│   ├── README.md                 #   Read this first — explains the convention
│   ├── general.instructions.md   #   Stub — write general repo rules
│   └── dbt.instructions.md       #   Stub — write dbt-specific rules
├── dbt/
│   ├── dbt_project.yml
│   ├── profiles.yml              # Pre-configured for DuckDB (local)
│   ├── seeds/                    # Source data (CSVs)
│   │   ├── customers.csv
│   │   ├── subscriptions.csv
│   │   ├── daily_usage_events.csv
│   │   └── feature_jobs.csv
│   ├── models/
│   │   ├── schema.yml            # Model + source definitions
│   │   ├── rpt_subscription_summary.sql  # Complete example model
│   │   └── rpt_usage_trend.sql   # ⬅ TASK A: Complete this model
│   ├── tests/
│   │   ├── test_active_users_lte_total.sql    # Example test (ERROR)
│   │   └── test_valid_subscription_dates.sql  # Example test (WARN)
│   └── macros/
│       ├── generate_schema_name.sql  # Schema routing (do not modify)
│       └── safe_divide.sql       # Helper macro
├── python/
│   ├── sync_to_target.py         # ⬅ TASK C: Extend this script
│   └── tests/
│       └── test_sync.py          # ⬅ TASK C: Implement test stub
├── go/
│   ├── go.mod
│   └── service/                  # ⬅ TASK D: One small exercise + interview reference
│       ├── etl_pipeline.go       #   Read-only — discussed in interview
│       └── data_contracts.go     #   Has one TODO for you
├── expected_outputs/
│   └── rpt_usage_trend.csv       # Validate your Task A output against this
├── DECISIONS.md                  # ⬅ TASK E: Write your findings + rationale here
└── README.md                     # This file
```

## Tasks

### Task A: Complete the dbt Model (SQL)

Open `dbt/models/rpt_usage_trend.sql`. The model config and one CTE (`source_usage`) are already written. Complete the remaining work:

1. **Implement `source_customers` CTE** — Join customers to subscriptions to get customer details alongside subscription info. Reference `rpt_subscription_summary.sql` for the join pattern.

2. **Implement `final` SELECT** — Join the two CTEs and compute:
   - `minutes_daily`, `sessions_daily` (daily totals per customer)
   - `minutes_7d`, `sessions_7d`, `active_days_7d` (7-day rolling window)
   - `minutes_30d`, `sessions_30d`, `active_days_30d` (30-day rolling window)
   - `avg_daily_minutes_7d`, `avg_daily_minutes_30d` (rolling averages)

   Use the `safe_divide` macro from `macros/` for any division.

3. **Validate your results** against `expected_outputs/rpt_usage_trend.csv`. Your output should match the expected row count and values. Note: the expected output validates **transformation correctness** (joins, window functions, normalization logic), not data cleanliness — anomalous source values flow through intentionally.

### Task B: Data Quality Tests (SQL)

Write data quality tests for the seed data and your new model. Place them in `dbt/tests/`.

Two example tests are provided — follow their pattern:
- `{{ config(severity='error' or 'warn', tags=[...]) }}`
- Include `ISSUE_TYPE` and `RECOMMENDED_ACTION` columns
- Choose ERROR vs WARN severity deliberately

There is no required number of tests. We're interested in the **breadth of issues you identify** and the **quality of your testing approach**.

### Task C: Extend the Python Sync Script

Open `python/sync_to_target.py`. The script syncs report models from CSV to SQLite. Complete 3 TODOs:

1. **Add `--dry-run` flag** — When set, read and parse each source CSV normally, log what would be synced (model name, row count, inferred types), but skip all database writes.

2. **Add JSON type mapping** — Add a mapping for JSON data to the `TYPE_MAP` dictionary.

3. **Implement the test stub** — In `python/tests/test_sync.py`, implement `test_json_null_vs_empty_array()` to verify correct handling of `[]` vs `NULL` JSON values.

### Task D: Go Validation Rule

Open `go/service/data_contracts.go`. The `validateETLRequest` function validates incoming ETL requests. There's a `TODO (Task D)` comment — add one validation rule: **reject request dates in the future**.

You don't need Go experience — follow the existing pattern in the function. AI tools can help with the syntax.

> **Note:** The Go files in `go/service/` will be discussed in the interview. Reviewing `etl_pipeline.go` (the 4-step pipeline) and the data contract structs beforehand is recommended.

### Task E: AI Instruction Files + Decisions

1. **Author AI instruction files** — Read `.ai-instructions/README.md` for the convention, then fill in the two stub files (`general.instructions.md` and `dbt.instructions.md`) with rules you'd want AI assistants to follow in this repo. Base them on what you learned during the exercise.

2. **Fill in `DECISIONS.md`** — Document the data issues you encountered (Task B) and explain the rationale behind your AI instruction rules.

## Deliverables

1. **Code** — Completed `rpt_usage_trend.sql`, data quality tests in `dbt/tests/`, updated `sync_to_target.py` + test, Go validation rule in `data_contracts.go`
2. **AI instructions** — Filled-in `.ai-instructions/general.instructions.md` and `dbt.instructions.md`
3. **DECISIONS.md** — Data issues found + AI instruction rationale

Return your work as a zip file or a link to a Git repository.
