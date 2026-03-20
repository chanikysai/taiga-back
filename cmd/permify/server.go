package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gorilla/mux"
	"taiga-back/pkg/evaluator" // Assuming pkg is importable
)

func main() {
	r := mux.NewRouter()

	// Serve static files from the public directory
	fs := http.FileServer(http.Dir("./public"))
	r.PathPrefix("/public/").Handler(http.StripPrefix("/public/", fs))

	// API endpoint for policy simulation
	r.HandleFunc("/api/v1/policies/simulate", handlePolicySimulation).Methods("POST")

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

func handlePolicySimulation(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Decode input from request body
	var input evaluator.SimulationInput
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&input); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Perform policy evaluation
	result := evaluator.EvaluatePolicy(input)

	// Encode and send the result
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}

// Helper to ensure file paths are within the project's public directory
func sanitizePath(dir string, requestedPath string) string {
	requestedPath = filepath.Clean(requestedPath)
	if !strings.HasPrefix(requestedPath, dir) {
		return "" // Invalid path, outside of the allowed directory
	}
	return requestedPath
}
