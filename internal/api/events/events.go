// Package events serves recent anomalies as JSON.
package events

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/deluxesande/shoal/internal/store"
)

// ServeRecent returns the recent anomalies saved in dbPath.
func ServeRecent(w http.ResponseWriter, dbPath string) {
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
}

func writeError(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	_, _ = w.Write([]byte(`{"error":"could not retrieve anomalies"}`))
}
