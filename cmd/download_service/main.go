package main

import (
	"29-09-2025-download_service/internal/api"
	"29-09-2025-download_service/internal/job"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	serverAddr    = ":8080"
	downloadsPath = "downloads"
)

func main() {
	scheduler := job.NewManager(downloadsPath)
	defer scheduler.Stop(context.Background())

	handler := api.NewHandler(scheduler)
	http.Handle("/jobs", http.HandlerFunc(handler.CreateJob))
	http.Handle("/jobs/", http.HandlerFunc(handler.GetJobStatus))

	srv := &http.Server{
		Addr:    serverAddr,
		Handler: http.DefaultServeMux,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalln("server error: ", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Println("http server forced to shut down: ", err)
	}

	scheduler.Stop(context.Background())

	log.Println("service stopped gracefully.")
}
