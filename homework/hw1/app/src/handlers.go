package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"
)

var isReady atomic.Bool

func withLogging(handler http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Println(r.Method, r.URL.Path)
		handler(w, r)
	})
}

func serve() error {
	handler := http.NewServeMux()
	handler.Handle("/{$}", withLogging(helloHandler))
	handler.Handle("/live", withLogging(liveHandler))
	handler.Handle("/ready", withLogging(readyHandler))
	handler.Handle("POST /unready", withLogging(readySetterHandler(false)))
	handler.Handle("POST /ready-on", withLogging(readySetterHandler(true)))

	server := http.Server{
		Addr:    fmt.Sprintf(":%v", cfg.Port),
		Handler: handler,
	}

	isReady.Store(true)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, os.Interrupt)

	errCh := make(chan error, 1)
	go func() {
		log.Println("Starting server on :", cfg.Port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case sig := <-stop:
		log.Printf("Received %s, shutting down...", sig)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Graceful shutdown failed: %v", err)
		return server.Close()
	}

	log.Println("Server stopped gracefully")
	return nil
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "hello\nversion: %v\nhostname: %v", cfg.Version, cfg.Hostname)
}

func liveHandler(w http.ResponseWriter, r *http.Request) {}

func readyHandler(w http.ResponseWriter, r *http.Request) {
	if !isReady.Load() {
		http.Error(w, "service not ready", http.StatusServiceUnavailable)
	}
}

func readySetterHandler(ready bool) http.HandlerFunc {
	return func(_ http.ResponseWriter, _ *http.Request) {
		isReady.Store(ready)
	}
}
