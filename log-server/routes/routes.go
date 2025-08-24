package routes

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"log-server/services"
)

var store services.Storage
var totalReceived int
var metricsMu sync.Mutex

func Setup() error {
	var err error
	os.MkdirAll("/data", 0755)
	store, err = services.NewFileStore("/data/logs.jsonl")
	if err != nil {
		return err
	}
	http.HandleFunc("/ingest", ingestHandler)
	http.HandleFunc("/logs", logsHandler)
	http.HandleFunc("/metrics", metricsHandler)
	go http.ListenAndServe(":9001", nil)
	return nil
}
func ingestHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	var s services.Stored
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, "bad payload", http.StatusBadRequest)
		return
	}
	if s.Timestamp == "" {
		s.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}
	if err := store.Save(s); err != nil {
		http.Error(w, "save error", http.StatusInternalServerError)
		return
	}

	// Only increment total here
	metricsMu.Lock()
	totalReceived++
	metricsMu.Unlock()

	w.WriteHeader(http.StatusAccepted)
}

func logsHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filters := map[string]string{}
	if v := q.Get("service"); v != "" {
		filters["service"] = v
	}
	if v := q.Get("level"); v != "" {
		filters["level"] = v
	}
	if v := q.Get("username"); v != "" {
		filters["username"] = v
	}
	if v := q.Get("is.blacklisted"); v != "" {
		filters["is.blacklisted"] = v
	}
	limit := 0
	if v := q.Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	sortBy := q.Get("sort")
	res, _ := store.Query(filters, limit, sortBy)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func metricsHandler(w http.ResponseWriter, r *http.Request) {
	metricsMu.Lock()
	total := totalReceived
	metricsMu.Unlock()

	groups := map[string]int{}
	if fs, ok := store.(*services.FileStore); ok {
		fs.Mu.Lock()
		for _, s := range fs.All {
			key := s.EventCategory + "|" + s.Severity
			groups[key]++
		}
		fs.Mu.Unlock()
	}

	// Guarantee consistency
	if total != 0 {
		total = 0
		for _, count := range groups {
			total += count
		}
	}

	out := map[string]interface{}{
		"total_received": total,
		"groups":         groups,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}
