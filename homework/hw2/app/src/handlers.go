package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"
)

var isReady atomic.Bool
var flagNewMessage atomic.Bool

func withLogging(handler http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Println(r.Method, r.RequestURI)
		handler(w, r)
	})
}

func newPublicHandler() http.Handler {
	handler := http.NewServeMux()
	handler.Handle("/{$}", withLogging(helloHandler))
	handler.Handle("/live", withLogging(liveHandler))
	handler.Handle("/ready", withLogging(readyHandler))
	handler.Handle("POST /unready", withLogging(readySetterHandler(false)))
	handler.Handle("POST /ready-on", withLogging(readySetterHandler(true)))
	handler.Handle("GET /message", withLogging(messageHandler))

	return handler
}

func newAdminHandler() http.Handler {
	handler := http.NewServeMux()
	handler.Handle("GET /admin/feature", withLogging(featureHandler))

	return handler
}

func serve() error {
	publicHandler := newPublicHandler()
	adminHandler := newAdminHandler()

	publicServer := http.Server{
		Addr:    fmt.Sprintf(":%v", cfg.Port),
		Handler: publicHandler,
	}

	adminServer := http.Server{
		Addr:    fmt.Sprintf(":%v", cfg.AdminPort),
		Handler: adminHandler,
	}

	isReady.Store(true)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, os.Interrupt)

	errCh := make(chan error, 2)

	go func() {
		log.Println("Starting server on :", cfg.Port)
		if err := publicServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("public server: %w", err)
		}
	}()

	go func() {
		log.Println("Starting admin server on :", cfg.AdminPort)
		if err := adminServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("admin server: %w", err)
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

	if err := publicServer.Shutdown(ctx); err != nil {
		log.Printf("Public server graceful shutdown failed: %v", err)
		return publicServer.Close()
	}
	if err := adminServer.Shutdown(ctx); err != nil {
		log.Printf("Admin server graceful shutdown failed: %v", err)
		_ = adminServer.Close()
	}

	log.Println("Server stopped gracefully")
	return nil
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	payload := map[string]string{
		"message":  "hello",
		"version":  cfg.Version,
		"hostname": cfg.Hostname,
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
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

func messageHandler(w http.ResponseWriter, _ *http.Request) {
	var message string

	if flagNewMessage.Load() {
		message = "new-greeting"
	} else {
		message = "old-greeting"
	}

	io.WriteString(w, message)
}

func featureHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	for flag, values := range query {
		switch flag {
		case "enabled":
			if len(values) == 0 {
				http.Error(w, "empty enabled value", http.StatusBadRequest)
				return
			}
			switch values[0] {
			case "true":
				flagNewMessage.Store(true)
			case "false":
				flagNewMessage.Store(false)
			default:
				http.Error(w, "unknown value: "+values[0], http.StatusNotFound)
				return
			}
		default:
			http.Error(w, "unknown flag: "+flag, http.StatusNotFound)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]bool{"new-greeting": flagNewMessage.Load()})
}
