# Trade Audit Logger

[![Go Version](https://img.shields.io/badge/Go-1.21%2B-blue.svg)](https://go.dev/)
[![License](https://img.shields.io/badge/License-Apache%202.0-green.svg)](LICENSE)

## Overview

Append-only audit log service for customs trade operations. Tamper-evident logging with hash chaining, event replay, and compliance-ready export. Designed for regulatory audit trails where every scoring decision, inspection result, and clearance action must be permanently recorded.

## Features

- **Hash-Chained Entries** -- Each log entry contains the SHA-256 hash of the previous entry, forming a tamper-evident chain.
- **Append-Only Storage** -- Entries cannot be modified or deleted once written.
- **Chain Integrity Verification** -- Detect any tampering by verifying the full hash chain at any time.
- **Fast Indexed Queries** -- Look up events by entity ID, timestamp range, or event type.
- **Compliance Export** -- Export audit logs as CSV or JSON for regulatory reporting.
- **Go Client Library** -- Integrate audit logging into other services with the provided client package.

## Event Types

| Event Type | Description |
|---|---|
| `SCORING_DECISION` | Risk scoring result for a trade entity |
| `INSPECTION_RESULT` | Outcome of a physical or documentary inspection |
| `CLEARANCE_ACTION` | Customs clearance granted or denied |
| `DECLARATION_FILED` | Trade declaration submitted |
| `AMENDMENT` | Declaration or record amendment |
| `PENALTY_ISSUED` | Penalty or fine issued |
| `REVIEW_COMPLETED` | Manual review completed |

## Quick Start

```bash
# Build
make build

# Run
./bin/logger

# Run with Docker
docker-compose up
```

## API Endpoints

| Method | Path | Description |
|---|---|---|
| `POST` | `/api/v1/events` | Write an audit event |
| `GET` | `/api/v1/events` | Query events (supports filters) |
| `GET` | `/api/v1/events/entity/{id}` | Query events by entity ID |
| `GET` | `/api/v1/verify` | Verify chain integrity |
| `GET` | `/api/v1/export` | Export events (CSV/JSON) |

## Query Parameters

- `entity_id` -- Filter by entity identifier
- `event_type` -- Filter by event type
- `start` -- Start of timestamp range (RFC 3339)
- `end` -- End of timestamp range (RFC 3339)
- `format` -- Export format: `json` (default) or `csv`

## Project Structure

```
trade-audit-logger/
  cmd/logger/          -- HTTP server entry point
  internal/
    store/             -- Append-only log store with indexing
    handler/           -- HTTP handlers (write, query, export)
    model/             -- Data models and event types
    crypto/            -- SHA-256 hash chain operations
  pkg/client/          -- Go client library
```

## Configuration

| Environment Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP server port |
| `LOG_LEVEL` | `info` | Logging level |
| `DATA_DIR` | `./data` | Directory for log storage |

## License

Apache License 2.0. See [LICENSE](LICENSE) for details.
