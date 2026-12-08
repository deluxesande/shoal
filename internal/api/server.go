package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/deluxesande/shoal/internal/store"
)

const localAddress = "127.0.0.1:8080"

func Serve(dbPath string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")

		if r.Host != localAddress {
			http.Error(w, "invalid host", http.StatusForbidden)
			return
		}

		anomalies, err := store.ListRecent(dbPath)
		if err != nil {
			log.Printf("list anomalies: %v", err)
			writeError(w)
			return
		}

		if anomalies == nil {
			anomalies = []store.StoredAnomaly{}
		}

		body, err := json.Marshal(anomalies)
		if err != nil {
			log.Printf("marshal anomalies: %v", err)
			writeError(w)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write(body); err != nil {
			log.Printf("write anomalies: %v", err)
		}
	})

	server := &http.Server{
		Addr:              localAddress,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	log.Printf("serving anomalies at http://%s/api/events", localAddress)
	return server.ListenAndServe()
}

func writeError(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	_, _ = w.Write([]byte(`{"error":"could not retrieve anomalies"}`))
}
