package metrics

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

// Metric represents a single policy evaluation event.
type Metric struct {
	Decision  string        `json:"decision"`
	Timestamp time.Time     `json:"timestamp"`
	LatencyMs float64       `json:"latency_ms"`
	Success   bool          `json:"success"`
	Error     string        `json:"error,omitempty"` // Store error message if applicable
}

// MetricsStore holds the collection of recorded metrics.
type MetricsStore struct {
	mu       sync.RWMutex
	Metrics  []Metric
	maxItems int // Limit the number of stored metrics to prevent memory leaks
}

// NewMetricsStore creates a new instance of MetricsStore.
func NewMetricsStore(maxItems int) *MetricsStore {
	return &MetricsStore{
		Metrics:  make([]Metric, 0, maxItems), // Pre-allocate capacity
		maxItems: maxItems,
	}
}

// AddMetric adds a new metric to the store.
func (ms *MetricsStore) AddMetric(decision string, success bool, latency time.Duration, err error) {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	metric := Metric{
		Decision:  decision,
		Timestamp: time.Now(),
		LatencyMs: float64(latency.Milliseconds()),
		Success:   success,
	}
	if err != nil {
		metric.Error = err.Error()
	}

	// Add metric and trim if exceeding maxItems
	ms.Metrics = append(ms.Metrics, metric)
	if len(ms.Metrics) > ms.maxItems {
		ms.Metrics = ms.Metrics[len(ms.Metrics)-ms.maxItems:] // Keep only the latest N metrics
	}
}

// GetMetrics returns a copy of the current metrics.
func (ms *MetricsStore) GetMetrics() []Metric {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	// Return a copy to prevent external modification
	metricsCopy := make([]Metric, len(ms.Metrics))
	copy(metricsCopy, ms.Metrics)
	return metricsCopy
}

// MetricsHandler is an http.HandlerFunc that serves the recorded metrics.
func MetricsHandler(store *MetricsStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		metrics := store.GetMetrics()
		json.NewEncoder(w).Encode(metrics)
	}
}
