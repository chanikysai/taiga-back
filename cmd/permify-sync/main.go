package main

import (
	"fmt"
	"log"
	"os"

	"github.com/permify/permify-go/pkg/client" // Assuming Permify Go SDK path

	"taiga-back/pkg/gitops" // Adjust import path as necessary
)

func main() {
	// Load configuration - this would typically come from environment variables or a config file
	// For this example, we'll use hardcoded values or values from `settings.ts` if we were to load them.
	// In a real CLI, you might use libraries like Viper or Cobra for config management.

	// Using placeholder values for demonstration. In a real scenario, these would be dynamically loaded.
	permifyAPIURL := os.Getenv("PERMIFY_API_URL")
	if permifyAPIURL == "" {
		// Fallback to default or error if not configured
		// For now, let's assume it's configured or mock it in tests.
		log.Println("Warning: PERMIFY_API_URL not set. Using placeholder.")
		permifyAPIURL = "http://localhost:3476" // Default Permify API address
	}
	permifyAPIKey := os.Getenv("PERMIFY_API_KEY")
	if permifyAPIKey == "" {
		log.Println("Warning: PERMIFY_API_KEY not set. Using placeholder.")
		// In a real app, this should be an error or a more secure handling mechanism.
		// permifyAPIKey = "YOUR_PERMIFY_API_KEY"
	}

	repoPath := os.Getenv("GIT_REPO_PATH")
	if repoPath == "" {
		// Default to current directory if not specified, but ideally this should be an argument or config.
		log.Println("Warning: GIT_REPO_PATH not set. Assuming current directory.")
		// Set repoPath to "." to represent the current directory.
		repoPath = "."
	}
	policyPath := os.Getenv("POLICY_PATH")
	if policyPath == "" {
		log.Println("Warning: POLICY_PATH not set. Using default 'policies/'.")
		policyPath = "policies/"
	}
	branch := os.Getenv("GIT_BRANCH")
	if branch == "" {
		log.Println("Warning: GIT_BRANCH not set. Using default 'main'.")
		branch = "main"
	}

	// Initialize Permify client
	// This part might need adjustment based on the actual permify-go SDK usage
	permifyClient, err := client.NewPermifyClient(client.WithAddress(permifyAPIURL), client.WithApiKey(permifyAPIKey))
	if err != nil {
		log.Fatalf("Failed to create Permify client: %v", err)
	}

	// Initialize Git repository client using the concrete RealGitRepo implementation
	gitRepo := gitops.NewRealGitRepo(repoPath)

	// Create and run the Syncer, passing the branch configuration
	syncer := gitops.NewSyncer(permifyClient, gitRepo, policyPath, branch)
	if err := syncer.Sync(); err != nil {
		log.Fatalf("Policy sync failed: %v", err)
	}

	fmt.Println("Policy sync process completed.")
}
