package integration_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"

	// Import the main package to access setupRouter and handlers
	main "taiga-back/cmd/permify" // Assuming 'main' is the package name in server.go
	"taiga-back/pkg/evaluator"     // Import evaluator to use its structs
)

// Helper function to create a new HTTP request
func newBenchmarkRequest(method, path string, payload interface{}) (*http.Request, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(method, path, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return req, nil
}

func TestBenchmarkEndpoint(t *testing.T) {
	// Initialize the router
	router := main.SetupRouter() // Access setupRouter from the main package

	// Create a test HTTP server
	ts := httptest.NewServer(router)
	defer ts.Close()

	testCases := []struct {
		name           string
		payload        evaluator.BenchmarkInput
		expectedStatus int
		expectBody     bool
		validateBody   func(*testing.T, evaluator.BenchmarkResult)
	}{
		{
			name: "Happy Path - Basic Benchmark",
			payload: evaluator.BenchmarkInput{
				SimulationInput: evaluator.SimulationInput{
					User:    evaluator.User{ID: "test-user-1", Name: "User One", Roles: []string{"admin"}},
					Resource: evaluator.Resource{ID: "doc-1", Type: "document"},
					Action:  evaluator.ActionRead,
				},
				NumRequests: 10,
				Concurrency: 2,
			},
			expectedStatus: http.StatusOK,
			expectBody:     true,
			validateBody: func(t *testing.T, result evaluator.BenchmarkResult) {
				if result.TotalRequests != 10 {
					t.Errorf("Expected TotalRequests to be 10, got %f", result.TotalRequests)
				}
				if result.SuccessCount != 10 {
					t.Errorf("Expected SuccessCount to be 10, got %f", result.SuccessCount)
				}
				if result.ErrorCount != 0 {
					t.Errorf("Expected ErrorCount to be 0, got %f", result.ErrorCount)
				}
				if result.TotalDuration <= 0 {
					t.Errorf("Expected TotalDuration to be positive, got %f", result.TotalDuration)
				}
				if result.AverageLatency <= 0 {
					t.Errorf("Expected AverageLatency to be positive, got %f", result.AverageLatency)
				}
				if result.Throughput <= 0 {
					t.Errorf("Expected Throughput to be positive, got %f", result.Throughput)
				}
			},
		},
		{
			name: "Edge Case - NumRequests Zero",
			payload: evaluator.BenchmarkInput{
				SimulationInput: evaluator.SimulationInput{
					User:    evaluator.User{ID: "test-user-2"},
					Resource: evaluator.Resource{ID: "doc-2"},
					Action:  evaluator.ActionWrite,
				},
				NumRequests: 0,
				Concurrency: 1,
			},
			expectedStatus: http.StatusBadRequest,
			expectBody:     false, // Expect an error message, not a BenchmarkResult body
		},
		{
			name: "Edge Case - Concurrency Zero",
			payload: evaluator.BenchmarkInput{
				SimulationInput: evaluator.SimulationInput{
					User:    evaluator.User{ID: "test-user-3"},
					Resource: evaluator.Resource{ID: "doc-3"},
					Action:  evaluator.ActionDelete,
				},
				NumRequests: 5,
				Concurrency: 0,
			},
			expectedStatus: http.StatusBadRequest,
			expectBody:     false,
		},
		{
			name: "Error Case - Simulated Backend Error",
			payload: evaluator.BenchmarkInput{
				SimulationInput: evaluator.SimulationInput{
					User:    evaluator.User{ID: "error-user", Name: "error_user"}, // Triggers simulated error
					Resource: evaluator.Resource{ID: "fail-doc", Type: "document"},
					Action:  evaluator.ActionRead,
				},
				NumRequests: 5,
				Concurrency: 1,
			},
			expectedStatus: http.StatusInternalServerError, // The handler will return 500 if RunBenchmark returns an error message
			expectBody:     false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req, err := newBenchmarkRequest(http.MethodPost, ts.URL+"/api/v1/policies/benchmark", tc.payload)
			if err != nil {
				t.Fatalf("Could not create request: %v", err)
			}

			res, err := ts.Client().Do(req)
			if err != nil {
				t.Fatalf("Could not send request: %v", err)
			}
			defer res.Body.Close()

			if res.StatusCode != tc.expectedStatus {
				bodyBytes := new(bytes.Buffer)
				bodyBytes.ReadFrom(res.Body)
				t.Errorf("Expected status %d, got %d. Body: %s", tc.expectedStatus, res.StatusCode, bodyBytes.String())
			}

			if tc.expectBody {
				var benchmarkResult evaluator.BenchmarkResult
				if err := json.NewDecoder(res.Body).Decode(&benchmarkResult); err != nil {
					t.Fatalf("Could not decode response body: %v", err)
				}
				if tc.validateBody != nil {
					tc.validateBody(t, benchmarkResult)
				}
			}
		})
	}

	t.Run("Malformed JSON Request", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/policies/benchmark", bytes.NewBufferString("{invalid json"))
		if err != nil {
			t.Fatalf("Could not create request: %v", err)
		}
		req.Header.Set("Content-Type", "application/json")

		res, err := ts.Client().Do(req)
		if err != nil {
			t.Fatalf("Could not send request: %v", err)
		}
		defer res.Body.Close()

		if res.StatusCode != http.StatusBadRequest {
			bodyBytes := new(bytes.Buffer)
			bodyBytes.ReadFrom(res.Body)
			t.Errorf("Expected status %d for malformed JSON, got %d. Body: %s", http.StatusBadRequest, res.StatusCode, bodyBytes.String())
		}
	})
}
