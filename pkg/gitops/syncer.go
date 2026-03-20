package gitops

import (
	"errors"
	"fmt"
	"strings"
)

// PermifyClient defines the interface for interacting with the Permify API.
type PermifyClient interface {
	ApplyPolicy(policyFile string) error
}

// GitRepo defines the interface for interacting with a Git repository.
type GitRepo interface {
	GetChangedFiles(branch string) ([]string, error)
	// ReadFileContent reads the content of a specific file from a given branch.
	ReadFileContent(branch string, filePath string) (string, error)
}

// Syncer is responsible for syncing policy changes from a Git repository to Permify.
type Syncer struct {
	PermifyClient PermifyClient
	GitRepo       GitRepo
	PolicyPath    string // Base path within the repository to look for policy files
	Branch        string // The branch to monitor for changes
}

// NewSyncer creates a new instance of Syncer.
func NewSyncer(client PermifyClient, repo GitRepo, policyPath string, branch string) *Syncer {
	// Ensure policy path ends with a separator for consistent checks
	if !strings.HasSuffix(policyPath, "/") {
		policyPath += "/"
	}
	return &Syncer{
		PermifyClient: client,
		GitRepo:       repo,
		PolicyPath:    policyPath,
		Branch:        branch,
	}
}

// Sync reads policy files from a Git repository and applies them to Permify.
func (s *Syncer) Sync() error {
	changedFiles, err := s.GitRepo.GetChangedFiles(s.Branch)
	if err != nil {
		return fmt.Errorf("failed to get changed files from Git: %w", err)
	}

	policiesToApply := []string{}
	for _, file := range changedFiles {
		// Check if the file is within the specified policy path and has a known policy extension.
		if s.isPolicyFile(file) {
			// Pass the branch to ReadFileContent for robust reading from the correct version.
			content, readErr := s.GitRepo.ReadFileContent(s.Branch, file)
			if readErr != nil {
				// Log this error but continue processing other files
				fmt.Printf("Warning: failed to read policy file %s from branch %s: %v
", file, s.Branch, readErr)
				continue
			}
			policiesToApply = append(policiesToApply, content)
		}
	}

	if len(policiesToApply) == 0 {
		fmt.Println("No policy changes detected.")
		return nil
	}

	for _, policyContent := range policiesToApply {
		applyErr := s.PermifyClient.ApplyPolicy(policyContent)
		if applyErr != nil {
			// If any policy fails to apply, we should return an error.
			// Depending on requirements, we might want to collect all errors.
			return fmt.Errorf("failed to apply policy to Permify: %w", applyErr)
		}
	}

	fmt.Printf("Successfully applied %d policy changes.
", len(policiesToApply))
	return nil
}

// isPolicyFile checks if a given file path is considered a policy file based on PolicyPath and common extensions.
func (s *Syncer) isPolicyFile(filePath string) bool {
	// Check if the file path starts with the configured policy path.
	if !strings.HasPrefix(filePath, s.PolicyPath) {
		return false
	}

	// Check for common policy file extensions. Add more as needed.
	// This assumes policy files might have extensions like .perm or .rego.
	hasValidExtension := strings.HasSuffix(filePath, ".perm") || strings.HasSuffix(filePath, ".rego")

	return hasValidExtension
}
