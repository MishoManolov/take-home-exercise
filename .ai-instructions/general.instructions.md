---
applyTo: '**'
---

# General Instructions

- **Validate inputs early**: Always validate data at entry points (API requests, file parsing) to prevent invalid data from propagating. For example, reject future dates in ETL requests and ensure required fields are present.
- **Handle NULLs consistently**: Treat empty strings in CSV files as NULL values in databases, not as empty strings. This ensures data integrity across systems.
- **Use proper logging**: Log key operations (e.g., sync starts, row counts) with appropriate levels (INFO for progress, ERROR for failures) to aid debugging.
- **Write tests for edge cases**: Include tests for validation logic, type inference, and error handling, especially for boundary conditions like empty data or invalid formats.
- **Avoid hardcoded paths**: Use relative paths or configuration for file locations; adjust import paths in tests to ensure portability.
