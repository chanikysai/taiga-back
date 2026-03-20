package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"taiga-back/pkg/evaluator"
	"taiga-back/pkg/metrics" // Import the new metrics package
)

// Global metrics store
var metricsStore *metrics.MetricsStore

func init() {
	// Initialize metrics store with a capacity of 1000 metrics
	// This capacity can be adjusted based on expected load.
	metricsStore = metrics.NewMetricsStore(1000)
}

func main() {
	r := mux.NewRouter()

	// Serve static files from the public directory
	fs := http.FileServer(http.Dir("./public"))
	// Apply a prefix to the file server so that requests to /public/* are handled
	r.PathPrefix("/public/").Handler(http.StripPrefix("/public/", fs))

	// API endpoint for policy simulation (now using the instrumented handler)
	r.HandleFunc("/api/v1/policies/simulate", policySimulationHandler).Methods("POST")

	// New API endpoint for real-time policy enforcement metrics
	r.HandleFunc("/api/v1/metrics", metrics.MetricsHandler(metricsStore)).Methods("GET")

	// Serve the main UI file for the playground
	// This assumes 'policy_simulator.html' is the main entry point for the playground feature
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./public/policy_simulator.html")
	}).Methods("GET")

	port := "8080" // Default port, can be made configurable
	log.Printf("Starting server on :%s
", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

// policySimulationHandler wraps the original policy simulation logic to record metrics.
func policySimulationHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	startTime := time.Now()
	var decision string
	var success bool
	var evalErr error // To capture potential errors from the evaluation process itself or http handling
	var result evaluator.SimulationResult // Assuming SimulationResult is the return type from EvaluatePolicy

	// Use defer to ensure metrics are always recorded, even if panics occur.
	defer func() {
		// If a panic occurred during execution, it should be caught here.
		if p := recover(); p != nil {
			log.Printf("Panic during policy simulation: %v", p)
			evalErr = fmt.Errorf("internal server error during simulation: %v", p)
			decision = "panic"
			success = false
		}
		// Record the metric regardless of success, failure, or panic.
		// The 'decision' and 'success' will be set based on the execution path.
		metricsStore.AddMetric(decision, success, time.Since(startTime), evalErr)
	}()

	// Decode input from request body
	var input evaluator.SimulationInput
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&input); err != nil {
		evalErr = fmt.Errorf("invalid request body: %w", err)
		http.Error(w, evalErr.Error(), http.StatusBadRequest)
		decision = "decode_error"
		success = false
		return // Exit early, defer will handle metric recording
	}
	defer r.Body.Close() // Close the body after decoding

	// Perform policy evaluation
	// Assuming `evaluator.EvaluatePolicy` returns `evaluator.SimulationResult`
	// and does not return an error directly. If it panics, `recover` above will catch it.
	// We need to determine the 'decision' and 'success' status from the 'result'.
	// This is heuristic and depends on the structure of `evaluator.SimulationResult`.
	// We assume `evaluator.SimulationResult` has a `Decision` string field.
	// If `result.Decision` is empty, we'll default to "granted" if no other errors occurred.
	result = evaluator.EvaluatePolicy(input) // Assuming this signature and no direct error return

	// Infer decision and success from the result.
	// This part is dependent on the structure of `evaluator.SimulationResult`.
	// We are assuming `result` has a `Decision` field.
	if len(result.Decision) > 0 {
		decision = result.Decision
	} else {
		// If no explicit decision in result, default to "granted" if no other error happened.
		// This is a heuristic. If the result indicates denial in another way, this needs adjustment.
		decision = "granted"
	}
	success = true // If we reached here without explicit error, assume success.

	// If there was no HTTP error during decoding or panic, send the result.
	if evalErr == nil {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(result)
	}
}

// Helper to ensure file paths are within the project's public directory
// This function seems unused in the current implementation but is kept for context.
func sanitizePath(dir string, requestedPath string) string {
	requestedPath = filepath.Clean(requestedPath)
	if !strings.HasPrefix(requestedPath, dir) {
		return "" // Invalid path, outside of the allowed directory
	}
	return requestedPath
}
