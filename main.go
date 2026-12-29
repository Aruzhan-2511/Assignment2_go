package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Aruzhan-2511/Assignment2_go/internal/server"
	"github.com/Aruzhan-2511/Assignment2_go/internal/worker"
)

func main() {
	s := server.NewServer()

	stop := make(chan struct{})
	done := make(chan struct{})

	go worker.Run(stop, done, s.GetStats)

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: s.Routes(),
	}

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)

	go func() {
		log.Println("Server started on http://localhost:8080")

		if err := httpServer.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-signals

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Println("Shutdown error:", err)
	}

	close(stop)
	<-done

	log.Println("Server stopped")
}
