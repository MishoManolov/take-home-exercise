"""
Tests for sync_to_target.py
============================
Uses pytest with tmp_path for isolated database testing.
Each test creates its own SQLite database in a temp directory.
"""

import csv
import sqlite3
from pathlib import Path

import pytest

# Adjust import path — sync_to_target is in the parent directory
import sys
sys.path.insert(0, str(Path(__file__).resolve().parent.parent))

from sync_to_target import (
    infer_column_type,
    read_csv_with_types,
    generate_ddl,
    sync_model,
)


# ─── Fixtures ────────────────────────────────────────────────────

@pytest.fixture
def sample_csv(tmp_path) -> Path:
    """Create a simple CSV file for testing."""
    filepath = tmp_path / "test_data.csv"
    with open(filepath, "w", newline="") as f:
        writer = csv.writer(f)
        writer.writerow(["id", "name", "amount", "created_date"])
        writer.writerow(["1", "Alice", "99.5", "2025-01-01"])
        writer.writerow(["2", "Bob", "150.0", "2025-01-02"])
        writer.writerow(["3", "Charlie", "0.0", "2025-01-03"])
    return filepath


@pytest.fixture
def target_db(tmp_path) -> sqlite3.Connection:
    """Create a temporary SQLite database."""
    db_path = tmp_path / "test_target.db"
    conn = sqlite3.connect(str(db_path))
    yield conn
    conn.close()


# ─── Test: Type Inference ────────────────────────────────────────

def test_infer_integer():
    assert infer_column_type(["1", "2", "3", "100"]) == "INTEGER"


def test_infer_float():
    assert infer_column_type(["1.5", "2.0", "3.14"]) == "FLOAT"


def test_infer_date():
    assert infer_column_type(["2025-01-01", "2025-02-15"]) == "DATE"


def test_infer_text_fallback():
    assert infer_column_type(["hello", "world"]) == "TEXT"


def test_infer_empty_returns_text():
    assert infer_column_type(["", "", ""]) == "TEXT"


# ─── Test: DDL Generation ───────────────────────────────────────

def test_generate_ddl():
    ddl = generate_ddl("my_table", ["id", "name"], ["INTEGER", "TEXT"])
    assert "CREATE TABLE IF NOT EXISTS my_table" in ddl
    assert "id INTEGER" in ddl
    assert "name TEXT" in ddl


# ─── Test: Sync Model ───────────────────────────────────────────

def test_sync_model_success(target_db, sample_csv):
    result = sync_model(target_db, "test_model", sample_csv)
    assert result["status"] == "success"
    assert result["rows"] == 3

    cursor = target_db.execute("SELECT COUNT(*) FROM test_model")
    assert cursor.fetchone()[0] == 3


def test_sync_model_missing_file(target_db, tmp_path):
    missing = tmp_path / "does_not_exist.csv"
    result = sync_model(target_db, "missing_model", missing)
    assert result["status"] == "error"
    assert result["rows"] == 0


def test_sync_model_idempotent(target_db, sample_csv):
    """Running sync twice should produce the same row count (truncate + reload)."""
    sync_model(target_db, "test_model", sample_csv)
    result = sync_model(target_db, "test_model", sample_csv)
    assert result["rows"] == 3

    cursor = target_db.execute("SELECT COUNT(*) FROM test_model")
    assert cursor.fetchone()[0] == 3


# ─── TODO: Test JSON handling ────────────────────────────────────
#
# Write a test that verifies the sync correctly handles a CSV with a
# JSON-type column. Specifically, test the difference between:
#   - A row where the JSON column contains '[]' (empty array)
#   - A row where the JSON column is NULL (empty string in CSV)
#
# These should be stored differently in SQLite:
#   - '[]' → stored as the TEXT string '[]'
#   - '' (empty) → stored as NULL
#
# Hint: Create a CSV fixture with a "metadata" column containing JSON values,
# then sync it and query SQLite to verify the stored values.

def test_json_null_vs_empty_array(target_db, tmp_path):
    """Test that JSON empty array '[]' and NULL (from empty string) are stored differently."""
    # Create a CSV with a metadata column containing JSON
    csv_path = tmp_path / "json_test.csv"
    with open(csv_path, "w", newline="") as f:
        writer = csv.writer(f)
        writer.writerow(["id", "metadata"])
        writer.writerow(["1", "[]"])  # Empty array
        writer.writerow(["2", ""])    # Empty string -> NULL
    
    # Sync the model
    result = sync_model(target_db, "json_test", csv_path)
    assert result["status"] == "success"
    assert result["rows"] == 2
    
    # Query the database to verify storage
    cursor = target_db.execute("SELECT id, metadata FROM json_test ORDER BY id")
    rows = cursor.fetchall()
    
    # Row 1: id=1, metadata='[]'
    assert rows[0] == (1, "[]")
    
    # Row 2: id=2, metadata=NULL
    assert rows[1] == (2, None)
