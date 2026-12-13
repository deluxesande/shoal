// Package api serves the local anomaly dashboard and JSON API.
package api

import (
	"log"
	"net/http"
	"time"

	"github.com/deluxesande/shoal/internal/api/dashboard"
	"github.com/deluxesande/shoal/internal/api/events"
)

const localAddress = "127.0.0.1:8080"

// Serve runs the read-only dashboard and API at 127.0.0.1:8080.
func Serve(dbPath string) error {
	server := &http.Server{
		Addr:              localAddress,
		Handler:           newHandler(dbPath),
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	log.Printf("serving anomaly dashboard at http://%s/", localAddress)
	return server.ListenAndServe()
}

func newHandler(dbPath string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		dashboard.ServePage(w, r, dbPath)
	})
	mux.HandleFunc("GET /assets/dashboard.css", dashboard.ServeCSS)
	mux.HandleFunc("GET /api/events", func(w http.ResponseWriter, _ *http.Request) {
		events.ServeRecent(w, dbPath)
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Host != localAddress {
			http.Error(w, "invalid host", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
