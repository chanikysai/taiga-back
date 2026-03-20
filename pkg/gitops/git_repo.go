package gitops

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// GitRepo defines the interface for interacting with a Git repository.
// It now includes a Branch field to ensure operations are performed on the correct branch.
type GitRepo interface {
	GetChangedFiles(branch string) ([]string, error)
	// ReadFileContent reads the content of a specific file from a given branch.
	ReadFileContent(branch string, filePath string) (string, error)
}

// RealGitRepo implements the GitRepo interface using os/exec.
type RealGitRepo struct {
	RepoPath string
}

// NewRealGitRepo creates a new RealGitRepo.
func NewRealGitRepo(repoPath string) *RealGitRepo {
	return &RealGitRepo{RepoPath: repoPath}
}

// GetChangedFiles uses 'git diff --name-only <branch>' to get changed files relative to the repo root.
func (r *RealGitRepo) GetChangedFiles(branch string) ([]string, error) {
	cmd := exec.Command("git", "diff", "--name-only", branch)
	cmd.Dir = r.RepoPath // Set the working directory for the command

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		// Check for specific git errors, e.g., branch not found
		if strings.Contains(stderr.String(), "ambiguous argument") || strings.Contains(stderr.String(), "unknown revision") {
			return nil, fmt.Errorf("git branch '%s' not found or ambiguous in %s: %w", branch, r.RepoPath, err)
		}
		return nil, fmt.Errorf("git diff command failed: %s
Stderr: %s", err.Error(), stderr.String())
	}

	output := strings.TrimSpace(stdout.String())
	if output == "" {
		return []string{}, nil // No changes
	}

	// The paths returned by git diff --name-only are relative to the repository root.
	return strings.Split(output, "
"), nil
}

// ReadFileContent reads the content of a file from a specific branch using 'git show'.
func (r *RealGitRepo) ReadFileContent(branch string, filePath string) (string, error) {
	// Use 'git show <branch>:<filePath>' to get the content of the file from the specified branch.
	// This is more robust than reading directly from the filesystem, as it ensures we get the content
	// from the correct version of the repository.
	cmd := exec.Command("git", "show", fmt.Sprintf("%s:%s", branch, filePath))
	cmd.Dir = r.RepoPath // Set the working directory for the command

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		// Check for specific git errors, e.g., file not found in branch
		if strings.Contains(stderr.String(), "fatal: path") && strings.Contains(stderr.String(), "does not exist") {
			return "", fmt.Errorf("file '%s' not found in branch '%s' at repo '%s': %w", filePath, branch, r.RepoPath, err)
		}
		return "", fmt.Errorf("git show command failed for file '%s' in branch '%s': %s
Stderr: %s", filePath, branch, err.Error(), stderr.String())
	}

	return strings.TrimSpace(stdout.String()), nil
}
