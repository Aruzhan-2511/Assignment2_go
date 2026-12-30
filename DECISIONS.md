## Checkpoint – week 4 practice, 30.12.2026

Aruzhan, SE-2511. On my own (no partner): I wrote my answers first and checked them against my own code.
Decision 1 – Race detector experiments

| Version | DATA RACE | Result |
|---|---|---|
| Protected version | No | 1001/1001 requests |
| Separate Load() and Store() | No | 8 requests lost |
| Unprotected store | Yes | Server stopped responding |

The protected version counted all requests correctly. Separate Load() and Store() operations caused lost requests. The unprotected store caused a data race. Even a correct request count does not mean that the code is race-free.

Decision 2 – Mutex and data protection

In store.go, I use RLock() for Get(), Snapshot() and Len() because they only read data. I use Lock() for Set() and Delete() because they change the map. Snapshot() returns a copy to prevent unsafe access to the original map.

Decision 3 – Background worker

The worker prints statistics every 5 seconds. Main closes the stop channel to stop the worker. Main waits using <-done because otherwise the program could exit before the worker finishes.

Decision 4 – Counting 4xx responses

I would add another atomic.Int64 counter in server.go. The middleware would record the response status and increase the counter for 4xx responses. Atomic operations would protect the counter from data races.

Decision 5 – Changes after checkpoint

I added Len() in store.go to count keys without copying the whole map. I replaced Snapshot() with Len() in getStats() and GetStats(). This reduces unnecessary copying and lock time. I tested the changes, and the request counts matched.

### Summary

- Ping-pong: answered 6 card(s) (✓ 5, ~ 0, ✗ 1), in writing.
- Bug forecast (on my own): 3 of 3 symptoms forecast right.
- Change race: Empty the store – 3/3 tests in 8:31.
- Warm-up from memory: 8 of 9 right from memory.
- Checker: 10 of 10 requirements passed; 1145 parallel requests sent, 1145 counted.
- Recall: 5 of 6 answers about my code exactly right.

### Official check (A2 handout)

| #   | Check                       | Result | Note                                                                                                                                                                                     |
| --- | --------------------------- | ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | starts with -race, 405, 404 | Passed | I started the server with go run -race .. PUT /data returned 405 and GET /nope returned 404.                                                                                             |
| 2   | 400 and 404, both counted   | Passed | I sent a POST request without a value and got 400. Then I requested a key that does not exist and got 404. The request counter increased from 3 to 6.                                    |
| 3   | load generator, no race     | Passed | I ran go run ./cmd/load. I sent 1000 POST requests and got 1001 total requests, including /stats. All 1000 keys were saved. The counts matched and I did not see any data race warnings. |
| 4   | Ctrl+C under load           | Passed | I ran the load generator several times and pressed Ctrl+C. The worker and server stopped normally. The load generator showed connection refused because the server was stopped.          |

- The place, or “none found”: None found in store.go.
- Why it is too long – or why every line there needs the lock: The lock is used only when reading, writing, deleting or copying data from the map. JSON encoding happens outside the lock, so the lock is not held longer than needed.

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
| D2  | Shutdown with a timeout; running requests finish                       | Passed | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                   | Req. | Topic                        | Result | My prediction or written answer                                                                                                                                                                                                                                                                                                                                                                                                                                      | Did what A2 asks |
| ---------------------- | ---- | ---------------------------- | ------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- |
| Ctrl+C in the middle   | D2   | Graceful shutdown            | ✓      | Curl will receive the response because graceful shutdown allows running requests to finish. The program will stop approximately 2 seconds after pressing Ctrl+C.                                                                                                                                                                                                                                                                                                     | –                |
| Counting to five       | C3   | HTTP: routes, statuses, JSON | ✓      | The request counter will increase by 5 because every HTTP request is counted, including failed requests and the final GET /stats request.                                                                                                                                                                                                                                                                                                                            | –                |
| Main does not wait     | W3   | Goroutines and WaitGroup     | ✓      | The "Worker stopped" message may or may not appear. Without waiting for the worker, main can finish before the worker completes its execution. The program does not guarantee that the worker stops gracefully.                                                                                                                                                                                                                                                      | –                |
| A number as a value    | H1   | HTTP: routes, statuses, JSON | ✓      | 400 Bad Request {"error":"invalid JSON"}, Because Value is defined as a string, but the request contains an integer.                                                                                                                                                                                                                                                                                                                                                 | –                |
| Follow the stop signal | W2   | Channels, select, context    | ✗      | When I press Ctrl+C, signal.Notify() sends SIGINT to the signals channel, and main() receives it through <-signals. Then httpServer.Shutdown(ctx) shuts down the HTTP server with a 5-second timeout, and close(stop) sends the stop signal to the worker. In internal/worker/worker.go, Run() receives the signal through case <-stop: and returns, closing the done channel using defer close(done). Finally, main.go waits at <-done and prints "Server stopped". | –                |
| Who says 405?          | H6   | HTTP: routes, statuses, JSON | ✓      | HTTP/1.1 405 Method Not Allowed Content-Type: application/json Allow: GET, HEAD, POST {"error":"method not allowed"}                                                                                                                                                                                                                                                                                                                                                 | –                |

### Bug forecast – on my own

| Bug                      | My forecast                                                                                                                                                                                                 | What I saw                                                                                                                               | Result |
| ------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Atomic, but not together | Expected requests: 1001 Actual requests: 997 Lost increments: 4 Load() and Store() are individually atomic, but their combination is not atomic. go run ./cmd/load                                          | the counter lost 8 increments in both runs, but the store worked correctly.                                                              | ✓      |
| One word less            | The race detector reported a data race between Set() and Snapshot(). The mutex was unlocked before writing to the map. The server stopped responding, and the checker reported 0 of 1 requirements passed.  | WARNING: DATA RACE between Set() and Snapshot(). Checker result: 0 of 1 requirements passed. /stats returned a connection refused error. | ✓      |
| Break from what?         | After pressing Ctrl+C, the program kept printing "Worker stopped" and did not exit. The break statement exits only the select, not the for loop. The done channel is never closed, so main() waits forever. | The terminal repeatedly printed "Worker stopped" after Ctrl+C. The program did not terminate. The result matched my prediction.          | ✓      |

### Recall – my code from memory

| Question                                                                         | My answer                                              | Result |
| -------------------------------------------------------------------------------- | ------------------------------------------------------ | ------ |
| The exact name and type of your request counter, and the line that increases it. | requests atomic.Int64 s.requests.Add(1)                | ✓      |
| Which of your store methods use RLock, which use Lock?                           | Get and Snapshot use RLock. Set and Delete use Lock    | ✓      |
| Write the case that stops your worker, word for word.                            | case <-stop: log.Ptrintln("Worker stopped") return     | ✓      |
| The line in main that waits for the worker.                                      | <-done                                                 | ✓      |
| The timeout of your Shutdown, and the context it is made from.                   | context.WithTimeout(context.Background, 5*time.Second) | ~      |
| The full signature of your Get method, with the receiver.                        | func (s *Store[K, V]) Get(key K) (V, bool)             | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

I added a Len() method in store.go. Before, I used Snapshot() to count the keys, but it copied the whole map. Now I use Len() in getStats() and GetStats() to count the keys without copying the map. This is more efficient and the lock is held for less time. I tested it with the load generator, and the request counts matched.
