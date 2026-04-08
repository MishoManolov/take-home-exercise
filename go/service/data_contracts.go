package service

// data_contracts.go
// ==================
// Defines data contracts via Go structs with Parquet field tags, input validation
// for ETL requests, and a schema migration engine with version tracking.
//
// This file has one TODO for Task D. The rest is read-only context for
// interview discussion.

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"time"
)

// ─── Parquet Row Contracts ──────────────────────────────────────
// These structs define the schema of Parquet files written during extraction.
// The struct IS the contract — any field changes here affect all downstream
// consumers (S3 files, warehouse tables, dbt models).

// PendoVisitorRow is the contract for daily Pendo visitor telemetry.
type PendoVisitorRow struct {
	VisitorID  string `parquet:"name=visitor_id, type=BYTE_ARRAY, convertedtype=UTF8"`
	AccountID  string `parquet:"name=account_id, type=BYTE_ARRAY, convertedtype=UTF8"`
	AppID      string `parquet:"name=app_id, type=BYTE_ARRAY, convertedtype=UTF8"`
	VisitDate  string `parquet:"name=visit_date, type=BYTE_ARRAY, convertedtype=UTF8"`
	MinsOnApp  int64  `parquet:"name=mins_on_app, type=INT64"`
	NumEvents  int32  `parquet:"name=num_events, type=INT32"`
	NumGuides  int32  `parquet:"name=num_guides, type=INT32"`
}

// LicenseReportRow is the contract for daily licensing service snapshots.
type LicenseReportRow struct {
	AccountID       string `parquet:"name=account_id, type=BYTE_ARRAY, convertedtype=UTF8"`
	SubscriptionID  string `parquet:"name=subscription_id, type=BYTE_ARRAY, convertedtype=UTF8"`
	PlanName        string `parquet:"name=plan_name, type=BYTE_ARRAY, convertedtype=UTF8"`
	Seats           int32  `parquet:"name=seats, type=INT32"`
	ActiveUsers     int32  `parquet:"name=active_users, type=INT32"`
	LicenseStatus   string `parquet:"name=license_status, type=BYTE_ARRAY, convertedtype=UTF8"`
	ReportDate      string `parquet:"name=report_date, type=BYTE_ARRAY, convertedtype=UTF8"`
}

// SalesforceAccountRow is the contract for Salesforce CRM account data.
type SalesforceAccountRow struct {
	AccountID     string `parquet:"name=account_id, type=BYTE_ARRAY, convertedtype=UTF8"`
	AccountName   string `parquet:"name=account_name, type=BYTE_ARRAY, convertedtype=UTF8"`
	Industry      string `parquet:"name=industry, type=BYTE_ARRAY, convertedtype=UTF8"`
	Region        string `parquet:"name=region, type=BYTE_ARRAY, convertedtype=UTF8"`
	ARR           int64  `parquet:"name=arr, type=INT64"`
	EmployeeCount int32  `parquet:"name=employee_count, type=INT32"`
}


// ─── Input Validation ───────────────────────────────────────────
// Every ETL request is validated at the transport layer BEFORE reaching
// the controller. This is the data contract at the API boundary.

// ETLTransportRequest is the incoming HTTP request for triggering an ETL job.
type ETLTransportRequest struct {
	SourceName  string `json:"source_name"`  // Required: "pendo", "licensing", "salesforce"
	RequestDate string `json:"request_date"` // Required: YYYY-MM-DD
	FullRefresh bool   `json:"full_refresh"` // Optional: drop and reload
}

var validDateFormat = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
var validSources = map[string]bool{
	"pendo":      true,
	"licensing":  true,
	"salesforce": true,
}

// validateETLRequest validates the transport request before processing.
// Returns a list of validation errors (empty = valid).
func validateETLRequest(req *ETLTransportRequest) []string {
	var errors []string

	if req.SourceName == "" {
		errors = append(errors, "source_name is required")
	} else if !validSources[req.SourceName] {
		errors = append(errors, fmt.Sprintf("invalid source_name: %q (valid: pendo, licensing, salesforce)", req.SourceName))
	}

	if req.RequestDate == "" {
		errors = append(errors, "request_date is required")
	} else if !validDateFormat.MatchString(req.RequestDate) {
		errors = append(errors, fmt.Sprintf("request_date must be YYYY-MM-DD, got: %q", req.RequestDate))
	} else {
		// Parse the date and check if it's in the future
		parsedDate, _ := time.Parse("2006-01-02", req.RequestDate)
		if parsedDate.After(time.Now().Truncate(24 * time.Hour)) {
			errors = append(errors, "request_date cannot be in the future")
		}
	}

	return errors
}


// ─── Schema Migration Engine ────────────────────────────────────
// Manages versioned DDL changes to the warehouse schema. Each migration
// is a numbered step executed sequentially. Progress is tracked in a
// SCHEMA_MIGRATIONS table in the warehouse.

// MigrationStep represents a single schema change.
type MigrationStep struct {
	Version     int
	Description string
	SQL         string   // The DDL statement(s) to execute
	Reversible  bool     // Whether this migration can be rolled back
	RollbackSQL string   // DDL to undo this migration (if reversible)
}

// MigrationRecord tracks execution state in the warehouse.
type MigrationRecord struct {
	Version     int
	Description string
	Status      string    // "pending", "running", "completed", "failed"
	ExecutedAt  time.Time
	DurationMs  int64
	ErrorMsg    string
}

// Migrator manages schema migrations against the warehouse.
type Migrator struct {
	warehouse WarehouseExecutor
	logger    *slog.Logger
	steps     []MigrationStep
}

// WarehouseExecutor can run arbitrary SQL (used by the migrator).
type WarehouseExecutor interface {
	Execute(ctx context.Context, sql string) error
	Query(ctx context.Context, sql string) ([]MigrationRecord, error)
}

// NewMigrator creates a migrator with the defined migration steps.
func NewMigrator(warehouse WarehouseExecutor) *Migrator {
	return &Migrator{
		warehouse: warehouse,
		logger:    slog.Default(),
		steps:     defineMigrations(),
	}
}

// defineMigrations returns the ordered list of schema migrations.
// New migrations are always appended at the end — never modify existing steps.
func defineMigrations() []MigrationStep {
	return []MigrationStep{
		{
			Version:     1,
			Description: "Create raw_pendo_reports table",
			SQL: `CREATE TABLE IF NOT EXISTS raw_pendo_reports (
				visitor_id    VARCHAR(255),
				account_id    VARCHAR(255),
				app_id        VARCHAR(255),
				visit_date    DATE,
				mins_on_app   INTEGER,
				num_events    INTEGER,
				num_guides    INTEGER,
				loaded_at     TIMESTAMP DEFAULT CURRENT_TIMESTAMP
			)`,
			Reversible:  true,
			RollbackSQL: "DROP TABLE IF EXISTS raw_pendo_reports",
		},
		{
			Version:     2,
			Description: "Create raw_licensing_reports table",
			SQL: `CREATE TABLE IF NOT EXISTS raw_licensing_reports (
				account_id       VARCHAR(255),
				subscription_id  VARCHAR(255),
				plan_name        VARCHAR(100),
				seats            INTEGER,
				active_users     INTEGER,
				license_status   VARCHAR(50),
				report_date      DATE,
				loaded_at        TIMESTAMP DEFAULT CURRENT_TIMESTAMP
			)`,
			Reversible:  true,
			RollbackSQL: "DROP TABLE IF EXISTS raw_licensing_reports",
		},
		{
			Version:     3,
			Description: "Create raw_salesforce_reports table",
			SQL: `CREATE TABLE IF NOT EXISTS raw_salesforce_reports (
				account_id     VARCHAR(255),
				account_name   VARCHAR(500),
				industry       VARCHAR(255),
				region         VARCHAR(50),
				arr            BIGINT,
				employee_count INTEGER,
				loaded_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
			)`,
			Reversible:  true,
			RollbackSQL: "DROP TABLE IF EXISTS raw_salesforce_reports",
		},
		{
			Version:     4,
			Description: "Add source_app column to raw_pendo_reports",
			SQL:         "ALTER TABLE raw_pendo_reports ADD COLUMN source_app VARCHAR(100)",
			Reversible:  false, // ALTER TABLE DROP COLUMN not supported in all warehouses
			RollbackSQL: "",
		},
	}
}

// Migrate executes all pending migrations in order.
//
// For each step:
//   1. Check if the version is already completed in SCHEMA_MIGRATIONS
//   2. If not, execute the SQL
//   3. Record the result (success or failure) in SCHEMA_MIGRATIONS
//
// If a step fails, migration stops. The failed step is recorded with
// status="failed" and its error message.
func (m *Migrator) Migrate(ctx context.Context) error {
	// Ensure migration tracking table exists
	err := m.warehouse.Execute(ctx, `
		CREATE TABLE IF NOT EXISTS SCHEMA_MIGRATIONS (
			version      INTEGER PRIMARY KEY,
			description  VARCHAR(500),
			status       VARCHAR(20),
			executed_at  TIMESTAMP,
			duration_ms  INTEGER,
			error_msg    VARCHAR(2000)
		)
	`)
	if err != nil {
		return fmt.Errorf("failed to create SCHEMA_MIGRATIONS table: %w", err)
	}

	// Get already-completed migrations
	completed, err := m.warehouse.Query(ctx,
		"SELECT * FROM SCHEMA_MIGRATIONS WHERE status = 'completed' ORDER BY version")
	if err != nil {
		return fmt.Errorf("failed to query migration history: %w", err)
	}

	completedVersions := make(map[int]bool)
	for _, record := range completed {
		completedVersions[record.Version] = true
	}

	// Execute pending migrations
	for _, step := range m.steps {
		if completedVersions[step.Version] {
			m.logger.Info("Skipping completed migration",
				"version", step.Version,
				"description", step.Description,
			)
			continue
		}

		m.logger.Info("Executing migration",
			"version", step.Version,
			"description", step.Description,
		)

		start := time.Now()
		err := m.warehouse.Execute(ctx, step.SQL)
		durationMs := time.Since(start).Milliseconds()

		if err != nil {
			// Record failure
			m.warehouse.Execute(ctx, fmt.Sprintf(
				`INSERT INTO SCHEMA_MIGRATIONS (version, description, status, executed_at, duration_ms, error_msg)
				 VALUES (%d, '%s', 'failed', CURRENT_TIMESTAMP, %d, '%s')`,
				step.Version, step.Description, durationMs, err.Error(),
			))
			return fmt.Errorf("migration v%d failed: %w", step.Version, err)
		}

		// Record success
		m.warehouse.Execute(ctx, fmt.Sprintf(
			`INSERT INTO SCHEMA_MIGRATIONS (version, description, status, executed_at, duration_ms, error_msg)
			 VALUES (%d, '%s', 'completed', CURRENT_TIMESTAMP, %d, '')`,
			step.Version, step.Description, durationMs,
		))

		m.logger.Info("Migration completed",
			"version", step.Version,
			"duration_ms", durationMs,
		)
	}

	return nil
}
