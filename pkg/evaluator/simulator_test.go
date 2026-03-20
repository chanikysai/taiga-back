package evaluator

import (
	"testing"
	"time"
)

func TestRunBenchmark(t *testing.T) {
	// Test Case 1: Happy path - basic benchmark run
	t.Run("Happy path - basic benchmark", func(t *testing.T) {
		input := BenchmarkInput{
			SimulationInput: SimulationInput{
				User:    User{ID: "test-user", Name: "Test User", Roles: []string{"viewer"}},
				Resource: Resource{ID: "test-doc", Type: "document"},
				Action:  ActionRead,
			},
			NumRequests: 100,
			Concurrency: 10,
		}

		result := RunBenchmark(input)

		if result.ErrorMessage != "" {
			t.Fatalf("Expected no error, got: %s", result.ErrorMessage)
		}
		if result.TotalRequests != 100 {
			t.Errorf("Expected TotalRequests to be 100, got %d", result.TotalRequests)
		}
		if result.SuccessCount != 100 {
			t.Errorf("Expected SuccessCount to be 100, got %d", result.SuccessCount)
		}
		if result.ErrorCount != 0 {
			t.Errorf("Expected ErrorCount to be 0, got %d", result.ErrorCount)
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
		// Latency and Throughput are approximate due to time.Sleep,
		// so we won't assert exact values, just positivity.
	})

	// Test Case 2: Zero requests
	t.Run("Edge case - zero requests", func(t *testing.T) {
		input := BenchmarkInput{
			NumRequests: 0,
			Concurrency: 1,
		}
		result := RunBenchmark(input)

		if result.ErrorMessage == "" {
			t.Errorf("Expected an error message for zero requests, got none")
		}
		if result.ErrorMessage != "Number of requests must be positive." {
			t.Errorf("Expected specific error message, got: %s", result.ErrorMessage)
		}
	})

	// Test Case 3: Zero concurrency (should default to 1)
	t.Run("Edge case - zero concurrency", func(t *testing.T) {
		input := BenchmarkInput{
			SimulationInput: SimulationInput{
				User:    User{ID: "test-user"},
				Resource: Resource{ID: "test-doc"},
				Action:  ActionRead,
			},
			NumRequests: 5,
			Concurrency: 0, // Should default to 1
		}
		result := RunBenchmark(input)

		if result.ErrorMessage != "" {
			t.Fatalf("Expected no error, got: %s", result.ErrorMessage)
		}
		if result.TotalRequests != 5 {
			t.Errorf("Expected TotalRequests to be 5, got %d", result.TotalRequests)
		}
		if result.SuccessCount != 5 {
			t.Errorf("Expected SuccessCount to be 5, got %d", result.SuccessCount)
		}
	})

	// Test Case 4: Simulated errors
	t.Run("Error handling - simulated errors", func(t *testing.T) {
		input := BenchmarkInput{
			SimulationInput: SimulationInput{
				User:    User{ID: "error-user", Name: "error_user"}, // This user triggers a simulated error
				Resource: Resource{ID: "test-doc", Type: "document"},
				Action:  ActionRead,
			},
			NumRequests: 10,
			Concurrency: 2,
		}

		result := RunBenchmark(input)

		if result.ErrorMessage != "" {
			t.Fatalf("Expected no top-level error, got: %s", result.ErrorMessage)
		}
		if result.TotalRequests != 10 {
			t.Errorf("Expected TotalRequests to be 10, got %d", result.TotalRequests)
		}
		if result.SuccessCount != 0 { // All requests for "error_user" should fail
			t.Errorf("Expected SuccessCount to be 0, got %d", result.SuccessCount)
		}
		if result.ErrorCount != 10 {
			t.Errorf("Expected ErrorCount to be 10, got %d", result.ErrorCount)
		}
	})

	// Test Case 5: Concurrency greater than requests
	t.Run("Edge case - concurrency greater than requests", func(t *testing.T) {
		input := BenchmarkInput{
			SimulationInput: SimulationInput{
				User:    User{ID: "test-user"},
				Resource: Resource{ID: "test-doc"},
				Action:  ActionRead,
			},
			NumRequests: 3,
			Concurrency: 10, // Should be capped at NumRequests (3)
		}
		result := RunBenchmark(input)

		if result.ErrorMessage != "" {
			t.Fatalf("Expected no error, got: %s", result.ErrorMessage)
		}
		if result.TotalRequests != 3 {
			t.Errorf("Expected TotalRequests to be 3, got %d", result.TotalRequests)
		}
		if result.SuccessCount != 3 {
			t.Errorf("Expected SuccessCount to be 3, got %d", result.SuccessCount)
		}
	})

	// Test Case 6: Simulate slower requests
	t.Run("Slower requests simulation", func(t *testing.T) {
		input := BenchmarkInput{
			SimulationInput: SimulationInput{
				User:    User{ID: "slow-user", Name: "slow_user"}, // This user triggers a slower response
				Resource: Resource{ID: "test-doc", Type: "document"},
				Action:  ActionRead,
			},
			NumRequests: 5,
			Concurrency: 1,
		}

		startTime := time.Now()
		result := RunBenchmark(input)
		duration := time.Since(startTime)

		if result.ErrorMessage != "" {
			t.Fatalf("Expected no error, got: %s", result.ErrorMessage)
		}
		if result.TotalRequests != 5 {
			t.Errorf("Expected TotalRequests to be 5, got %d", result.TotalRequests)
		}
		if result.SuccessCount != 5 {
			t.Errorf("Expected SuccessCount to be 5, got %d", result.SuccessCount)
		}
		// Expect duration to be around 5 * 200ms = 1000ms (1 second) plus overhead
		if duration < 900*time.Millisecond || duration > 1500*time.Millisecond {
			t.Errorf("Expected total duration around 1000ms, got %v", duration)
		}
	})
}