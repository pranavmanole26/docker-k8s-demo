package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"k8s-rest-demo/config"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func main() {

	// debug := os.Getenv("DEBUG")

	mux := http.NewServeMux()

	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "true")
	})

	mux.HandleFunc("/live", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "true")
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello, %s!", os.Getenv("FULL_NAME"))
	})

	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {

		// Parse the JSON request body into a struct.

		user := struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}{}

		json.NewDecoder(r.Body).Decode(&user)
		defer r.Body.Close()

		uname := user.Username
		pwd := user.Password
		dbUname := strings.TrimSpace(os.Getenv("USER_NAME"))
		dbPwd := strings.TrimSpace(os.Getenv("PASSWORD"))

		// if debug == "true" {
		// 	log.Printf("Received login request: username=%s, password=%s", uname, pwd)
		// 	log.Printf("Stored credentials: username=%s, password=%s", dbUname, dbPwd)
		// }

		if strings.EqualFold(uname, dbUname) && strings.EqualFold(pwd, dbPwd) {
			fmt.Fprintf(w, "Login successful!")
		} else {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		}
	})

	appConfig, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", appConfig.Server.Port),
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Listen for termination signals.
	sigCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// Start HTTP server in a separate goroutine.
	serverErr := make(chan error, 1)

	go func() {
		log.Println("HTTP server starting on :8080")

		err := server.ListenAndServe()

		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
			return
		}

		serverErr <- nil
	}()

	// Wait for termination signal or server failure.
	select {
	case <-sigCtx.Done():
		log.Println("Termination signal received")

	case err := <-serverErr:
		if err != nil {
			log.Fatalf("HTTP server failed: %v", err)
		}
		return
	}

	// Allow ongoing requests to complete.
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	log.Println("Initiating graceful shutdown")

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Graceful shutdown failed: %v", err)

		// Forcefully close remaining connections.
		if closeErr := server.Close(); closeErr != nil {
			log.Printf("Force close failed: %v", closeErr)
		}
	}

	log.Println("HTTP server stopped")

}
