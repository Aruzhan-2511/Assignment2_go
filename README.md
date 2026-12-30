# Assignment 2 – Concurrent Web Server

Student: Aruzhan Kazhumuratova  
Group: SE-2511

## Project description

This project is a concurrent HTTP server written in Go using only the standard library. It stores key-value pairs in memory and supports creating, reading and deleting data. The server also counts requests, reports statistics and supports graceful shutdown.

## How to run

Requirements: Go 1.27 or higher.

Start the server:

`go run .`

The server runs at http://localhost:8080.

## API endpoints

| Method | Endpoint | Description |
|---|---|---|
| POST | /data | Store a key-value pair |
| GET | /data | Get all stored pairs |
| GET | /data/{key} | Get a specific pair |
| DELETE | /data/{key} | Delete a specific pair |
| GET | /stats | Get server statistics |

## Example requests

Create a pair:

`curl -i -X POST localhost:8080/data -H 'Content-Type: application/json' -d '{"key":"name","value":"Aruzhan"}'`

Get all data:

`curl -i localhost:8080/data`

Get a specific key:

`curl -i localhost:8080/data/name`

Get statistics:

`curl -i localhost:8080/stats`

Delete a key:

`curl -i -X DELETE localhost:8080/data/name`

Request a missing key (404):

`curl -i localhost:8080/data/none`

Send an invalid request (400):

`curl -i -X POST localhost:8080/data -H 'Content-Type: application/json' -d '{"key":"test"}'`

Use an unsupported method (405):

`curl -i -X PUT localhost:8080/data`

## Concurrency

The generic store uses sync.RWMutex to protect the map. Get, Snapshot and Len use RLock because they only read data. Set and Delete use Lock because they modify data.

The request counter uses atomic.Int64. All HTTP requests are counted, including requests that return errors.

## Background worker

The background worker runs in a separate goroutine. It uses time.Ticker to print the number of requests and stored keys every 5 seconds.

## Graceful shutdown

The server handles SIGINT and SIGTERM. When Ctrl+C is pressed, the worker stops and the HTTP server shuts down with a 5-second timeout. The main function waits for the worker to finish before exiting.

## Testing

I tested the API endpoints using curl.

To check for data races, I started the server with:

`go run -race .`

In another terminal, I ran:

`go run ./cmd/load`

The load generator uses 50 goroutines, and each goroutine sends 20 POST requests.

Test results:

- POST requests sent: 1000
- Failed requests: 0
- Total requests sent: 1001
- Server reported requests: 1001
- Stored keys: 1000
- Counts match: true

The total is 1001 because the final GET /stats request is also counted. No data race warnings appeared during the protected server test.

## Checkpoint improvement

After the checkpoint, I added the Len() method to count keys without copying the whole map. This avoids unnecessary copying and reduces the time the read lock is held.

The checkpoint report is included in DECISIONS.md.