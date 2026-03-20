package evaluator

import (
	"fmt"
	"sync"
	"time"
)

// Assume types for policy evaluation inputs and outputs exist or need to be defined.
// For now, I'll create simplified ones.

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Roles []string `json:"roles"`
}

type Resource struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

type Action string

const (
	ActionRead  Action = "read"
	ActionWrite Action = "write"
	ActionDelete Action = "delete"
	ActionList Action = "list"
)

type SimulationInput struct {
	User     User `json:"user"`
	Resource Resource `json:"resource"`
	Action   Action `json:"action"`
	Context  map[string]interface{} `json:"context,omitempty"` // e.g., tenant ID, project ID
}

type PolicySnippet struct {
	PolicyID  string `json:"policy_id"`
	RuleName  string `json:"rule_name"`
	Result    bool   `json:"result"` // Whether this rule was matched
	Condition string `json:"condition"` // Simplified representation of the condition
}

type SimulationResult struct {
	Decision      bool            `json:"decision"` // e.g., allowed, denied
	PolicySnippets []PolicySnippet `json:"policy_snippets"`
	Error         string          `json:"error,omitempty"`
}

type BenchmarkInput struct {
	SimulationInput SimulationInput `json:"simulation_input"`
	NumRequests     int             `json:"num_requests"`
	Concurrency     int             `json:"concurrency"` // Number of concurrent goroutines
}

type BenchmarkResult struct {
	TotalRequests  int     `json:"total_requests"`
	SuccessCount   int     `json:"success_count"`
	ErrorCount     int     `json:"error_count"`
	TotalDuration  float64 `json:"total_duration_ms"`  // Total duration in milliseconds
	AverageLatency float64 `json:"average_latency_ms"` // Average latency per request in milliseconds
	Throughput     float64 `json:"throughput_rps"`    // Throughput in requests per second
	ErrorMessage   string  `json:"error_message,omitempty"`
}

// EvaluatePolicy simulates a policy evaluation.
// In a real scenario, this would involve loading policies, 
// parsing them, and applying evaluation logic.
// For this placeholder, it will return a dummy result.
func EvaluatePolicy(input SimulationInput) SimulationResult {
	time.Sleep(time.Duration(50+time.Now().UnixNano()%50) * time.Millisecond) // Simulate 50-100ms latency

	// TODO: Integrate logic here for hierarchical roles and group memberships.
	// This would involve:
	// 1. Traversing role hierarchies to determine all effective roles for a user.
	// 2. Checking group memberships for the user and any roles they possess.
	// 3. Applying policies based on these expanded roles and memberships.
	// Rule 1: Admins can read any resource
	isAdmin := false
	for _, role := range input.User.Roles {
		if role == "admin" {
			isAdmin = true
			break
		}
	}
	if isAdmin && input.Action == ActionRead {
		decision = true
		snippets = append(snippets, PolicySnippet{
			PolicyID:  "core-policy",
			RuleName:  "allow-admin-read",
			Result:    true,
			Condition: "user.roles contains 'admin' AND action == 'read'",
		})
	}

	// Rule 2: Deny write access to "confidential" resources unless user is "privileged"
	isPrivileged := false
	for _, role := range input.User.Roles {
		if role == "privileged" {
			isPrivileged = true
			break
		}
	}
	if input.Resource.Type == "confidential" && input.Action == ActionWrite && !isPrivileged {
		decision = false // Overrides previous allow if applicable
		snippets = append(snippets, PolicySnippet{
			PolicyID:  "security-policy",
			RuleName:  "deny-confidential-write-unprivileged",
			Result:    true, // This rule was matched and applied
			Condition: "resource.type == 'confidential' AND action == 'write' AND NOT user.roles contains 'privileged'",
		})
	} else if input.Resource.Type == "confidential" && input.Action == ActionWrite && isPrivileged {
		// If privileged user tries to write to confidential, allow
		decision = true
		snippets = append(snippets, PolicySnippet{
			PolicyID:  "security-policy",
			RuleName:  "allow-confidential-write-privileged",
			Result:    true,
			Condition: "resource.type == 'confidential' AND action == 'write' AND user.roles contains 'privileged'",
		})
	}

	// Rule 3: Allow general read access to "public" resources
	if input.Resource.Type == "public" && input.Action == ActionRead {
		decision = true
		snippets = append(snippets, PolicySnippet{
			PolicyID:  "general-access",
			RuleName:  "allow-public-read",
			Result:    true,
			Condition: "resource.type == 'public' AND action == 'read'",
		})
	}

	// Example of setting error for benchmarking purposes and specific test cases
	var evalError string
	if input.User.ID == "error_user" {
		evalError = "Simulated error for 'error_user'"
		decision = false // Explicitly deny on error
	} else if input.User.ID == "slow_user" {
		time.Sleep(200 * time.Millisecond) // Simulate a slower response
	}

	return SimulationResult{
		Decision:       decision,
		PolicySnippets: snippets,
		Error:          evalError,
	}
}

// RunBenchmark executes policy evaluations under simulated load.
func RunBenchmark(input BenchmarkInput) BenchmarkResult {
	if input.NumRequests <= 0 {
		return BenchmarkResult{ErrorMessage: "Number of requests must be positive."}
	}
	if input.Concurrency <= 0 {
		input.Concurrency = 1 // Default to 1 if concurrency is not positive
	}
	if input.Concurrency > input.NumRequests {
		input.Concurrency = input.NumRequests
	}

	var (
		wg          sync.WaitGroup
		successMu   sync.Mutex
		errorMu     sync.Mutex
		totalTimeMu sync.Mutex
	)

	successCount := 0
	errorCount := 0
	totalDuration := time.Duration(0)

	requestsPerWorker := input.NumRequests / input.Concurrency
	remainderRequests := input.NumRequests % input.Concurrency

	startTime := time.Now()

	for i := 0; i < input.Concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			numRequestsForWorker := requestsPerWorker
			if workerID < remainderRequests {
				numRequestsForWorker++
			}

			for j := 0; j < numRequestsForWorker; j++ {
				callStartTime := time.Now()
				result := EvaluatePolicy(input.SimulationInput)
				callDuration := time.Since(callStartTime)

				totalTimeMu.Lock()
				totalDuration += callDuration
				totalTimeMu.Unlock()

				if result.Error != "" {
					errorMu.Lock()
					errorCount++
					errorMu.Unlock()
				} else {
					successMu.Lock()
					successCount++
					successMu.Unlock()
				}
			}
		}(i)
	}

	wg.Wait()

	overallDuration := time.Since(startTime)
	totalDurationMs := float64(overallDuration.Nanoseconds()) / float64(time.Millisecond)
	
	avgLatencyMs := 0.0
	if input.NumRequests > 0 {
		avgLatencyMs = float64(totalDuration.Nanoseconds()) / float64(input.NumRequests) / float64(time.Millisecond)
	}

	throughputRPS := 0.0
	if overallDuration.Seconds() > 0 {
		throughputRPS = float64(input.NumRequests) / overallDuration.Seconds()
	}

	return BenchmarkResult{
		TotalRequests:  input.NumRequests,
		SuccessCount:   successCount,
		ErrorCount:     errorCount,
		TotalDuration:  totalDurationMs,
		AverageLatency: avgLatencyMs,
		Throughput:     throughputRPS,
	}
}

