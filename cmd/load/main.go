package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	const workers = 50
	const requestsPerWorker = 20

	var wg sync.WaitGroup
	var sent atomic.Int64
	var failed atomic.Int64

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func(workerID int) {
			defer wg.Done()

			for j := 0; j < requestsPerWorker; j++ {
				data := map[string]string{
					"key":   fmt.Sprintf("key-%d-%d", workerID, j),
					"value": fmt.Sprintf("value-%d-%d", workerID, j),
				}

				body, _ := json.Marshal(data)

				sent.Add(1)

				resp, err := client.Post(
					"http://localhost:8080/data",
					"application/json",
					bytes.NewReader(body),
				)

				if err != nil {
					failed.Add(1)
					continue
				}

				if resp.StatusCode != http.StatusCreated {
					failed.Add(1)
				}

				resp.Body.Close()
			}
		}(i)
	}

	wg.Wait()

	resp, err := client.Get("http://localhost:8080/stats")
	if err != nil {
		fmt.Println("Stats request failed:", err)
		return
	}
	defer resp.Body.Close()

	var stats struct {
		Requests int64 `json:"requests"`
		Keys     int   `json:"keys"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		fmt.Println("Failed to decode stats:", err)
		return
	}

	fmt.Println("POST requests sent:", sent.Load())
	fmt.Println("Failed requests:", failed.Load())
	fmt.Println("Total requests sent:", sent.Load()+1)
	fmt.Println("Server reported requests:", stats.Requests)
	fmt.Println("Stored keys:", stats.Keys)
	fmt.Println("Counts match:", sent.Load()+1 == stats.Requests)
}
