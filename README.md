# Assignment 2: Concurrent Web Server

Key-value server in Go (standard library only, Go 1.22+).

## Run

```
go run .
```

The server listens on :8080. Stop it with Ctrl+C.

## Endpoints

| Method | Path | Result |
|---|---|---|
| POST | /data | 201, or 400 for invalid input |
| GET | /data | 200, all pairs |
| GET | /data/{key} | 200 or 404 |
| DELETE | /data/{key} | 200 or 404 |
| GET | /stats | 200, requests, keys, uptime_seconds |

A wrong method returns 405 and an unknown path returns 404. All errors are JSON: `{"error":"..."}`.

## Sample curl session

Start the server, then run these commands in a second terminal (Windows cmd or bash).
The `Date` and `Content-Length` headers are left out.

Store a pair:

```
curl -i -X POST localhost:8080/data -d "{\"key\":\"k1\",\"value\":\"v1\"}"
HTTP/1.1 201 Created
Content-Type: application/json

{"key":"k1","value":"v1"}
```

A missing value:

```
curl -i -X POST localhost:8080/data -d "{\"key\":\"k2\"}"
HTTP/1.1 400 Bad Request
Content-Type: application/json

{"error":"key and value are required"}
```

Get all pairs:

```
curl localhost:8080/data
{"k1":"v1"}
```

Get one pair:

```
curl localhost:8080/data/k1
{"key":"k1","value":"v1"}
```

A key that does not exist:

```
curl -i localhost:8080/data/k9
HTTP/1.1 404 Not Found
Content-Type: application/json

{"error":"key k9 not found"}
```

Delete a pair:

```
curl -X DELETE localhost:8080/data/k1
{"deleted":"k1"}
```

A wrong method:

```
curl -i -X PUT localhost:8080/data
HTTP/1.1 405 Method Not Allowed
Allow: GET, HEAD, POST
Content-Type: application/json

{"error":"method not allowed"}
```

Statistics (the uptime will differ):

```
curl localhost:8080/stats
{"requests":8,"keys":0,"uptime_seconds":12}
```

## Race test

Start the server with the race detector in the first terminal:

```
go run -race .
```

Run the load generator in the second terminal:

```
go run ./cmd/load
```

It starts 50 goroutines, and each one sends 20 `POST /data` requests with its own keys.
On a freshly started server the result was `failed=0` and
`{"requests":1001,"keys":1000,...}`: 1000 POST requests plus the final `GET /stats`.
The server printed no `WARNING: DATA RACE`.

The runs without the locks are described in DECISIONS.md.
