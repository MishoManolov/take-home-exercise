#!/usr/bin/env python3
"""
sync_to_target.py
=================
Syncs dbt report models from the analytics warehouse to a target SQLite database
for low-latency embedded dashboards.

Reads from source CSVs (simulating warehouse tables) and writes to SQLite
with automatic DDL generation and type mapping.

Usage:
    python sync_to_target.py
    python sync_to_target.py --models rpt_subscription_summary
    python sync_to_target.py --full-refresh
"""

import argparse
import csv
import logging
import os
import sqlite3
import sys
import time
from pathlib import Path

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [%(levelname)s] %(message)s",
)
logger = logging.getLogger(__name__)

# ─── Configuration ───────────────────────────────────────────────

BASE_DIR = Path(__file__).resolve().parent.parent
SEEDS_DIR = BASE_DIR / "dbt" / "seeds"
EXPECTED_DIR = BASE_DIR / "expected_outputs"
TARGET_DB = BASE_DIR / "python" / "target.db"

# Models available for sync: source_path relative to project root
SYNC_MODELS = {
    "rpt_subscription_summary": SEEDS_DIR / "subscriptions.csv",
    "rpt_usage_trend": EXPECTED_DIR / "rpt_usage_trend.csv",
}

BATCH_SIZE = 500

# Type mapping: inferred CSV types → SQLite DDL types
# The sync reads CSV headers and sample values to infer types,
# then maps to SQLite column types for CREATE TABLE.
TYPE_MAP = {
    "INTEGER": "INTEGER",
    "FLOAT": "REAL",
    "TEXT": "TEXT",
    "DATE": "TEXT",       # SQLite has no native DATE; store as ISO string
    "TIMESTAMP": "TEXT",
    "BOOLEAN": "INTEGER",
    "JSON": "TEXT",       # SQLite stores JSON as TEXT; empty array '[]' is valid JSON, NULL is NULL
}


def infer_column_type(values: list[str]) -> str:
    """Infer a column type from a sample of string values.

    Examines non-empty values to determine if the column is INTEGER, FLOAT,
    DATE, or TEXT. Returns the most specific type that fits all values.
    """
    non_empty = [v for v in values if v.strip()]
    if not non_empty:
        return "TEXT"

    # Check integer
    try:
        for v in non_empty:
            int(v)
        return "INTEGER"
    except ValueError:
        pass

    # Check float
    try:
        for v in non_empty:
            float(v)
        return "FLOAT"
    except ValueError:
        pass

    # Check date (YYYY-MM-DD)
    import re
    if all(re.match(r"^\d{4}-\d{2}-\d{2}$", v) for v in non_empty):
        return "DATE"

    # Check timestamp (ISO 8601-ish)
    if all(re.match(r"^\d{4}-\d{2}-\d{2}T", v) for v in non_empty):
        return "TIMESTAMP"

    # Check JSON (arrays or objects)
    if all(v.strip().startswith(('[', '{')) for v in non_empty):
        return "JSON"

    return "TEXT"


def read_csv_with_types(filepath: Path) -> tuple[list[str], list[str], list[dict]]:
    """Read a CSV file and infer column types from data.

    Returns:
        (column_names, column_types, rows)
    """
    with open(filepath, "r", newline="") as f:
        reader = csv.DictReader(f)
        rows = list(reader)

    if not rows:
        return [], [], []

    columns = list(rows[0].keys())

    # Sample up to 50 rows for type inference
    sample_size = min(50, len(rows))
    col_types = []
    for col in columns:
        sample_values = [rows[i][col] for i in range(sample_size)]
        inferred = infer_column_type(sample_values)
        col_types.append(TYPE_MAP.get(inferred, "TEXT"))

    return columns, col_types, rows


def generate_ddl(table_name: str, columns: list[str], col_types: list[str]) -> str:
    """Generate a CREATE TABLE statement from column names and types."""
    col_defs = [f"    {col} {ctype}" for col, ctype in zip(columns, col_types)]
    return f"CREATE TABLE IF NOT EXISTS {table_name} (\n" + ",\n".join(col_defs) + "\n);"


def sync_model(
    conn: sqlite3.Connection,
    model_name: str,
    source_path: Path,
    full_refresh: bool = False,
    dry_run: bool = False,
) -> dict:
    """Sync a single model from CSV source to SQLite target.

    Returns a result dict with model name, row count, duration, and status.
    """
    start = time.time()
    logger.info(f"Syncing {model_name} from {source_path}")

    if not source_path.exists():
        logger.error(f"Source file not found: {source_path}")
        return {"model": model_name, "rows": 0, "duration_s": 0, "status": "error"}

    columns, col_types, rows = read_csv_with_types(source_path)
    if not columns:
        logger.warning(f"No data found in {source_path}")
        return {"model": model_name, "rows": 0, "duration_s": 0, "status": "empty"}

    if dry_run:
        logger.info(f"  Dry run: {model_name}: {len(rows)} rows with types {dict(zip(columns, col_types))}")
        duration = round(time.time() - start, 2)
        return {"model": model_name, "rows": len(rows), "duration_s": duration, "status": "dry-run"}

    cursor = conn.cursor()

    try:
        if full_refresh:
            logger.info(f"  Full refresh: dropping {model_name}")
            cursor.execute(f"DROP TABLE IF EXISTS {model_name}")

        # Create table if not exists
        ddl = generate_ddl(model_name, columns, col_types)
        cursor.execute(ddl)

        # Truncate before load (idempotent: re-running replaces all data)
        cursor.execute(f"DELETE FROM {model_name}")

        # Batch insert
        placeholders = ", ".join(["?"] * len(columns))
        insert_sql = f"INSERT INTO {model_name} ({', '.join(columns)}) VALUES ({placeholders})"

        for i in range(0, len(rows), BATCH_SIZE):
            batch = rows[i : i + BATCH_SIZE]
            values = [
                tuple(row[col] if row[col] != "" else None for col in columns)
                for row in batch
            ]
            cursor.executemany(insert_sql, values)

        conn.commit()
        duration = round(time.time() - start, 2)
        logger.info(f"  ✅ {model_name}: {len(rows)} rows in {duration}s")
        return {"model": model_name, "rows": len(rows), "duration_s": duration, "status": "success"}

    except Exception as e:
        conn.rollback()
        duration = round(time.time() - start, 2)
        logger.error(f"  ❌ {model_name} failed: {e}")
        return {"model": model_name, "rows": 0, "duration_s": duration, "status": "error"}


# TODO: Add a --dry-run flag to the argument parser below.
#       When --dry-run is set, the script should:
#       1. Read and parse each source CSV as normal
#       2. Log what WOULD be synced (model name, row count, inferred types)
#       3. Skip all database writes (no CREATE TABLE, no INSERT, no DELETE)
#       4. The sync_model function should still return a result dict with status="dry-run"
#
#       Hint: you can pass a dry_run parameter to sync_model, or check it before calling.

def main():
    parser = argparse.ArgumentParser(description="Sync report models to target database")
    parser.add_argument(
        "--models",
        nargs="+",
        choices=list(SYNC_MODELS.keys()),
        default=list(SYNC_MODELS.keys()),
        help="Specific models to sync (default: all)",
    )
    parser.add_argument(
        "--full-refresh",
        action="store_true",
        help="Drop and recreate tables before loading",
    )
    parser.add_argument(
        "--dry-run",
        action="store_true",
        help="Simulate sync without writing to database",
    )

    args = parser.parse_args()

    logger.info(f"Target database: {TARGET_DB}")
    conn = sqlite3.connect(str(TARGET_DB))

    results = []
    for model_name in args.models:
        source_path = SYNC_MODELS[model_name]
        result = sync_model(conn, model_name, source_path, full_refresh=args.full_refresh, dry_run=args.dry_run)
        results.append(result)

    conn.close()

    # Summary
    logger.info("\n── Sync Summary ──")
    for r in results:
        logger.info(f"  {r['model']}: {r['rows']} rows ({r['status']}) in {r['duration_s']}s")

    failed = [r for r in results if r["status"] == "error"]
    if failed:
        logger.error(f"\n{len(failed)} model(s) failed")
        sys.exit(1)


if __name__ == "__main__":
    main()
