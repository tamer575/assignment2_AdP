## Checkpoint – week 4 practice, 01.01.2027

Tamerlan, SE-2533. Reviewer: Dias.

### Summary

- Ping-pong: answered 3 card(s) (✓ 3, ~ 0, ✗ 0), asked or judged 3.
- Sabotage: found the bug in 12:45, 0 hint(s) – One word less.
- Change race: How many since last time? – 3/3 tests in 0:26.
- Warm-up from memory: 9 of 9 right from memory.
- Checker: 9 of 9 requirements passed; 1078 parallel requests sent, 1078 counted.
- Recall: 6 of 6 answers about my code exactly right.

### Official check (A2 handout)

| #   | Check                       | Result | Note |
| --- | --------------------------- | ------ | ---- |
| 1   | starts with -race, 405, 404 | Passed | –    |
| 2   | 400 and 404, both counted   | Passed | –    |
| 3   | load generator, no race     | Passed | –    |
| 4   | Ctrl+C under load           | Passed | –    |

- The place, or “none found”: server.go, Stats: len(s.store.Snapshot()) copies the whole map under RLock
- Why it is too long – or why every line there needs the lock: Only the number of keys is needed. A Len() method with RLock and len(s.data) holds the lock much shorter, and writers wait less.

#### Requirements sweep

| ID  | Requirement                                                                  | Result | Note |
| --- | ---------------------------------------------------------------------------- | ------ | ---- |
| H1  | POST /data stores the pair: 201; bad JSON, missing or empty field: 400       | OK     | –    |
| H2  | GET /data returns all pairs as one JSON object                               | OK     | –    |
| H3  | GET /data/{key}: 200 or 404                                                  | OK     | –    |
| H4  | DELETE /data/{key}: 200 or 404                                               | OK     | –    |
| H5  | GET /stats: requests, keys, uptime_seconds                                   | OK     | –    |
| H6  | Method patterns on ServeMux: wrong method 405, unknown path 404              | OK     | –    |
| C1  | The store is protected by a mutex                                            | OK     | –    |
| C2  | The request counter is protected                                             | OK     | –    |
| C3  | Every request is counted, also 400, 404 and 405                              | OK     | –    |
| C4  | go run -race . reports nothing under load; the README says how it was tested | OK     | –    |
| W1  | Prints requests and keys every 5 seconds with a time.Ticker                  | OK     | –    |
| W2  | Stops on a signal, the loop uses select                                      | OK     | –    |
| W3  | Stops the ticker and reports; main waits for it                              | OK     | –    |
| D1  | main catches SIGINT and SIGTERM                                              | OK     | –    |
| D2  | Shutdown with a timeout; running requests finish                             | OK     | –    |
| D3  | http.ErrServerClosed is not an error; final message, exit code 0             | OK     | –    |
| G1  | Store[K comparable, V any] with Set, Get, Delete, Snapshot (a copy)          | OK     | –    |
| G2  | The server uses Store[string, string]                                        | OK     | –    |

### Checker (check.go)

| ID  | Requirement                                                            | Result | Note |
| --- | ---------------------------------------------------------------------- | ------ | ---- |
| H1  | POST /data stores the pair: 201; bad JSON, missing or empty field: 400 | Passed | –    |
| H2  | GET /data returns all pairs as one JSON object                         | Passed | –    |
| H3  | GET /data/{key}: 200 or 404                                            | Passed | –    |
| H4  | DELETE /data/{key}: 200 or 404                                         | Passed | –    |
| H5  | GET /stats: requests, keys, uptime_seconds                             | Passed | –    |
| H6  | Method patterns on ServeMux: wrong method 405, unknown path 404        | Passed | –    |
| C1  | The store is protected by a mutex                                      | Passed | –    |
| C2  | The request counter is protected                                       | Passed | –    |
| C3  | Every request is counted, also 400, 404 and 405                        | Passed | –    |

### Sabotage – my hunt

| Step                | What I wrote                                                                   |
| ------------------- | ------------------------------------------------------------------------------ |
| Proof               | go run -race . go run ./cmd/load saw: Data race expected: Everithing is loaded |
| The bug and why     | store.go map is written without lock                                           |
| The harmless change | store.go using Lock instead of RLock                                           |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                    | Req. | Topic                    | Result | My prediction                                                                                            | Did what A2 asks |
| ----------------------- | ---- | ------------------------ | ------ | -------------------------------------------------------------------------------------------------------- | ---------------- |
| Ctrl+C in the middle    | D2   | Graceful shutdown        | ✓      | curl will get a response about 3 seconds after the request, and the program will finish right after that | –                |
| Between Lock and Unlock | C1   | Mutex, atomic, races     | ✓      | –                                                                                                        | –                |
| Where is the go?        | C2   | Goroutines and WaitGroup | ✓      | –                                                                                                        | –                |

### Recall – my code from memory

| Question                                                                         | My answer                                 | Result |
| -------------------------------------------------------------------------------- | ----------------------------------------- | ------ |
| The exact name and type of your request counter, and the line that increases it. | requests atomic.Int64                     | ✓      |
| Which of your store methods use RLock, which use Lock?                           | RLock: Get, Snapshot. Lock: Set, Delete   | ✓      |
| Write the case that stops your worker, word for word.                            | case <-ctx.Done():                        | ✓      |
| The line in main that waits for the worker.                                      | wg.Wait()                                 | ✓      |
| The timeout of your Shutdown, and the context it is made from.                   | 5 sec                                     | ✓      |
| The full signature of your Get method, with the receiver.                        | func (s \*Store[K, V]) Get(k K) (V, bool) | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)
