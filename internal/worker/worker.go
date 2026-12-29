package worker

import (
	"log"
	"time"
)

func Run(
	stop <-chan struct{},
	done chan<- struct{},
	getStats func() (int64, int),
) {
	ticker := time.NewTicker(5 * time.Second)

	defer close(done)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			requests, keys := getStats()
			log.Printf("Requests: %d, Keys: %d", requests, keys)

		case <-stop:
			log.Println("Worker stopped")
			return
		}
	}
}
