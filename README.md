# Assignment 2: Concurrent Web Server

Key-value server in Go (standard library only, Go 1.22+).

## Run

-- go run .

The server listens on :8080. Stop it with Ctrl+C.

## Endpoints
| Method | Path | Result |
|---|---|---|
| POST | /data | 201, or 400 for invalid input |
| GET | /data | 200, all pairs |
| GET | /data/{key} | 200 or 404 |
| DELETE | /data/{key} | 200 or 404 |
| GET | /stats | 200, requests, keys, uptime_seconds |

## Load test

--go run -race .
--go run ./cmd/load
