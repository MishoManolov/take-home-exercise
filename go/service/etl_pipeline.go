package service

// etl_pipeline.go
// ================
// Orchestrates the 4-step ETL pipeline for extracting data from external APIs,
// uploading to S3, copying into the data warehouse, and archiving stale data.
//
// This file is READ-ONLY for the exercise. Review the code and answer the
// questions in DECISIONS.md.

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"
)

// ─── Interfaces ─────────────────────────────────────────────────

// Doer abstracts HTTP calls for testability. In production this wraps
// http.Client; in tests it's replaced with a mock.
type Doer interface {
	Do(req *Request) (*Response, error)
}

// S3Client abstracts S3 operations.
type S3Client interface {
	Upload(ctx context.Context, bucket, key string, data []byte) error
	Download(ctx context.Context, bucket, key string) ([]byte, error)
}

// WarehouseClient abstracts data warehouse operations.
type WarehouseClient interface {
	CopyInto(ctx context.Context, stage, table string) (int64, error)
	DeleteByDate(ctx context.Context, table string, date string) error
}

// ─── Input / Output structs ─────────────────────────────────────

// ExtractInput defines what an extraction job needs.
type ExtractInput struct {
	SourceName string // e.g., "pendo", "salesforce", "licensing"
	APIBaseURL string
	Token      string
	DateRead   string // YYYY-MM-DD
	FilePath   string // local temp file path for writing
}

// ETLResult captures the outcome of each pipeline step.
type ETLResult struct {
	StepName  string
	RowCount  int64
	Duration  time.Duration
	Status    string // "success", "error", "skipped"
	Error     error
}

// ─── ETL Controller ─────────────────────────────────────────────

// ETLController orchestrates the 4-step pipeline.
type ETLController struct {
	httpClient      Doer
	s3              S3Client
	warehouse       WarehouseClient
	logger          *slog.Logger
	s3Bucket        string
	s3Prefix        string
	warehouseStage  string
}

// NewETLController creates a controller with all dependencies injected.
func NewETLController(
	httpClient Doer,
	s3 S3Client,
	warehouse WarehouseClient,
	s3Bucket string,
	s3Prefix string,
	warehouseStage string,
) *ETLController {
	return &ETLController{
		httpClient:     httpClient,
		s3:             s3,
		warehouse:      warehouse,
		logger:         slog.Default(),
		s3Bucket:       s3Bucket,
		s3Prefix:       s3Prefix,
		warehouseStage: warehouseStage,
	}
}

// RunETL executes the full 4-step pipeline for a given source and date.
//
// Step 1: Extract    — Call the source API, write results to a local Parquet file
// Step 2: Upload     — Upload the Parquet file to S3
// Step 3: CopyInto   — COPY INTO the warehouse table from the S3 stage
// Step 4: Archive    — Delete stale data from the warehouse for the given date
//
// If any step fails, the pipeline stops and returns the results so far.
func (c *ETLController) RunETL(ctx context.Context, input *ExtractInput) []ETLResult {
	results := make([]ETLResult, 0, 4)
	tableName := fmt.Sprintf("raw_%s_reports", input.SourceName)
	s3Key := fmt.Sprintf("%s/%s/%s.parquet", c.s3Prefix, input.SourceName, input.DateRead)

	// ── Step 1: Extract from API ────────────────────────────
	c.logger.Info("Step 1: Extracting from API",
		"source", input.SourceName,
		"date", input.DateRead,
	)
	start := time.Now()

	data, err := c.extractFromAPI(ctx, input)
	results = append(results, ETLResult{
		StepName: "extract",
		RowCount: int64(len(data)),
		Duration: time.Since(start),
		Status:   statusFromErr(err),
		Error:    err,
	})
	if err != nil {
		c.logger.Error("Extract failed", "error", err)
		return results
	}

	// ── Step 2: Upload to S3 ────────────────────────────────
	c.logger.Info("Step 2: Uploading to S3",
		"bucket", c.s3Bucket,
		"key", s3Key,
	)
	start = time.Now()

	err = c.s3.Upload(ctx, c.s3Bucket, s3Key, data)
	results = append(results, ETLResult{
		StepName: "upload",
		RowCount: 0,
		Duration: time.Since(start),
		Status:   statusFromErr(err),
		Error:    err,
	})
	if err != nil {
		c.logger.Error("S3 upload failed", "error", err)
		return results
	}

	// ── Step 3: Copy into warehouse ─────────────────────────
	c.logger.Info("Step 3: COPY INTO warehouse",
		"stage", c.warehouseStage,
		"table", tableName,
	)
	start = time.Now()

	rowsCopied, err := c.warehouse.CopyInto(ctx, c.warehouseStage+"/"+s3Key, tableName)
	results = append(results, ETLResult{
		StepName: "copy_into",
		RowCount: rowsCopied,
		Duration: time.Since(start),
		Status:   statusFromErr(err),
		Error:    err,
	})
	if err != nil {
		c.logger.Error("COPY INTO failed", "error", err)
		return results
	}

	// ── Step 4: Archive old data ────────────────────────────
	c.logger.Info("Step 4: Archiving stale data",
		"table", tableName,
		"date", input.DateRead,
	)
	start = time.Now()

	err = c.warehouse.DeleteByDate(ctx, tableName, input.DateRead)
	results = append(results, ETLResult{
		StepName: "archive",
		RowCount: 0,
		Duration: time.Since(start),
		Status:   statusFromErr(err),
		Error:    err,
	})
	if err != nil {
		c.logger.Error("Archive failed", "error", err)
	}

	return results
}

// ─── Internal helpers ───────────────────────────────────────────

// extractFromAPI calls the external API with pagination, accumulating all
// pages into a single byte slice (Parquet-encoded).
//
// Each page of results is fetched sequentially. If the API returns an error
// on any page, the partial file is deleted and the error is returned.
func (c *ETLController) extractFromAPI(ctx context.Context, input *ExtractInput) ([]byte, error) {
	var allData []byte
	page := 1
	totalPages := 1

	for page <= totalPages {
		url := fmt.Sprintf("%s/api/v1/%s?date=%s&page=%d",
			input.APIBaseURL, input.SourceName, input.DateRead, page)

		req := &Request{
			Method: "GET",
			URL:    url,
			Headers: map[string]string{
				"Authorization": "Bearer " + input.Token,
			},
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			// Clean up partial file on error
			os.Remove(input.FilePath)
			return nil, fmt.Errorf("API request failed on page %d: %w", page, err)
		}

		if resp.StatusCode != 200 {
			os.Remove(input.FilePath)
			return nil, fmt.Errorf("API returned status %d on page %d", resp.StatusCode, page)
		}

		allData = append(allData, resp.Body...)
		totalPages = resp.TotalPages
		page++
	}

	c.logger.Info("Extraction complete",
		"source", input.SourceName,
		"pages", totalPages,
		"bytes", len(allData),
	)

	return allData, nil
}

func statusFromErr(err error) string {
	if err != nil {
		return "error"
	}
	return "success"
}

// ─── Simplified HTTP types (stand-in for net/http) ──────────────

type Request struct {
	Method  string
	URL     string
	Headers map[string]string
}

type Response struct {
	StatusCode int
	Body       []byte
	TotalPages int
}
