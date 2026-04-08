.PHONY: clean package validate

# ── Candidate packaging ──────────────────────────────────────────
# Produces a clean zip excluding internal files, build artifacts,
# and anything in .gitignore.

EXERCISE_NAME := acme-saas-take-home
EXCLUDE_PATTERNS := \
	--exclude='$(EXERCISE_NAME).zip' \
	--exclude='*/_*' \
	--exclude='*.duckdb' \
	--exclude='*.duckdb.wal' \
	--exclude='*/__pycache__/*' \
	--exclude='*/.pytest_cache/*' \
	--exclude='*.pyc' \
	--exclude='*/.DS_Store' \
	--exclude='*/.user.yml' \
	--exclude='*/dbt/target/*' \
	--exclude='*/dbt/dbt_packages/*' \
	--exclude='*/dbt/logs/*' \
	--exclude='*/dbt/package-lock.yml' \
	--exclude='*/python/target.db' \
	--exclude='*/.vscode/*' \
	--exclude='*/.git/*'

package: clean
	@echo "📦 Packaging candidate exercise..."
	@cd .. && zip -r take-home-exercise/$(EXERCISE_NAME).zip take-home-exercise/ \
		$(EXCLUDE_PATTERNS) \
		-x 'take-home-exercise/$(EXERCISE_NAME).zip'
	@echo "✅ Created $(EXERCISE_NAME).zip"
	@echo "── Contents ──"
	@unzip -l $(EXERCISE_NAME).zip | tail -1

# ── Clean build artifacts ────────────────────────────────────────

clean:
	@echo "🧹 Cleaning build artifacts..."
	rm -rf dbt/target dbt/dbt_packages dbt/logs
	rm -f dbt/package-lock.yml
	rm -f dbt/target/*.duckdb dbt/target/*.duckdb.wal
	find . -type d -name __pycache__ -exec rm -rf {} + 2>/dev/null || true
	find . -type d -name .pytest_cache -exec rm -rf {} + 2>/dev/null || true
	rm -f python/target.db
	rm -f $(EXERCISE_NAME).zip
	@echo "✅ Clean"

# ── Quick validation (run answer key, diff expected output) ──────

validate:
	@echo "🔍 Running validation..."
	cd dbt && dbt seed --profiles-dir . 2>&1 | tail -3
	cd dbt && dbt run --profiles-dir . --full-refresh 2>&1 | tail -5
	cd dbt && dbt test --profiles-dir . 2>&1 | tail -8
	cd python && python -m pytest tests/ -v 2>&1 | tail -15
	@echo "✅ Validation complete"
