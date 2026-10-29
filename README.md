# Heldnav Risk Engine (Go)

Go standard-library service for the Heldnav collateral desk. It lists markets and positions, and checks whether a proposed borrow stays inside the market maximum LTV.

Requires Go 1.21+. No third-party dependencies.

## Run

```bash
go test ./...
go run ./cmd/heldnav
```

The server listens on port `8080` (`PORT` overrides it). Desk-book tests pass. Borrowing-limit tests fail until the candidate task is implemented.

## Layout

- `cmd/heldnav/main.go` starts the HTTP server
- `internal/desk/` contains market, position, and sample-book data
- `internal/risk/` contains the borrow-check business logic
- `internal/httpapi/` exposes the JSON API
- `internal/` tests cover the domain behavior

## API

- `GET /health`
- `GET /v1/markets` and `GET /v1/markets/{id}`
- `GET /v1/positions` and `GET /v1/positions/{id}`
- `POST /v1/borrow-check` with `collateral_value`, `existing_debt`, `additional_borrow`, `max_ltv_bps`
- `POST /v1/positions/{id}/borrow-check` with `additional_borrow`

## Candidate task: implement `EvaluateBorrow`

Implement only `EvaluateBorrow` in `internal/risk/borrowing_limit.go`. Return the existing `BorrowResult` with `Allowed`, `MaxDebt`, and `TotalDebt`. Return an error when `maxLTVBps` is above `10_000`.

1. `maxDebt = collateralValue * maxLTVBps / 10_000`, using integer division.
2. `totalDebt = existingDebt + additionalBorrow`.
3. `allowed = totalDebt <= maxDebt`. Borrowing exactly at the limit is allowed.
4. An LTV above `10_000` is invalid.

Assume supplied values are non-negative and multiplication and addition fit in an `int64`. Do not change the result type, HTTP handlers, or tests. Do not add dependencies. Only edit the named function.
