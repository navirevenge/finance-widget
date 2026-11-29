# api

Small local Go API serving `GET /v1/dashboard` from the contract fixture (`../contract/dashboard.sample.json`).

## Run

```sh
cd api
go run ./cmd/server                # listens on 127.0.0.1:8080
curl -s localhost:8080/v1/dashboard
```

| Flag | Default | Notes |
|---|---|---|
| `-addr` | `127.0.0.1:8080` | Localhost only. The iOS Simulator can reach it. Use `-addr :8080` to test from a physical iPhone on the same Wi-Fi (that also exposes it to everyone on the network). |
| `-fixture` | `../contract/dashboard.sample.json` | Re-read on every request, so edits apply without a restart. |

Responses:

- `200` with the dashboard JSON (`Content-Type: application/json`, `Cache-Control: no-store`). `HEAD` is supported.
- `405` with `{"error": "method not allowed"}` and `Allow: GET, HEAD` for other methods.
- `500` with `{"error": "invalid dashboard: ..."}` naming each bad field when the fixture is invalid, or `{"error": "fixture unavailable"}` when it can't be read (the detail goes to the server log only).

## Layout

- `cmd/server`: flags, `net/http` server with timeouts, graceful shutdown on Ctrl-C.
- `internal/dashboard`: types, strict decoding, `Validate()`, totals, `Handler`, request logging.
  - `Handler` takes a `Loader` function instead of a path, so the Lambda entrypoint (#12) can pass an S3 loader with no other changes.

## Tests

```sh
go test -race ./...
```

- The contract fixture decodes and validates; the allocation total is 361600 (components not counted twice).
- Editing `capone` to 37500 in a temp copy is served as 340000 on the next request.
- Each validation rule, decode rejection, 405, `HEAD`, error bodies, and one log line per request.
- **Golden contract test:** the handler's real response must match `contract/dashboard.schema.json` and equal the fixture.
- **Schema rejection tests:** broken copies of the fixture (misspelled or unknown fields, string or fractional amounts, negatives, missing fields, bad ids or timestamps) must be rejected by both the schema and the Go decoder.

`github.com/santhosh-tekuri/jsonschema/v6` is used by the tests only; the server binary depends on the standard library alone.
