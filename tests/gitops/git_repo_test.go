package gitops

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Helper function to create a dummy Git repository for testing.
func createDummyGitRepo(t *testing.T, repoPath string) {
	// Ensure the directory exists
	err := os.MkdirAll(repoPath, 0755)
	if err != nil {
		t.Fatalf("Failed to create directory %s: %v", repoPath, err)
	}

	// Initialize Git repository
	cmd := exec.Command("git", "init")
	cmd.Dir = repoPath
	err = cmd.Run()
	if err != nil {
		t.Fatalf("Failed to initialize git repo at %s: %v", repoPath, err)
	}

	// Create dummy files
	// policy1.txt in policies/
	policyDir := filepath.Join(repoPath, "policies")
	err = os.MkdirAll(policyDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create policies directory: %v", err)
	}
	err = os.WriteFile(filepath.Join(policyDir, "policy1.perm"), []byte("policy content for policy1.txt"), 0644)
	if err != nil {
		t.Fatalf("Failed to write policy1.perm: %v", err)
	}
	err = os.WriteFile(filepath.Join(policyDir, "policy2.rego"), []byte("policy content for policy2.rego"), 0644)
	if err != nil {
		t.Fatalf("Failed to write policy2.rego: %v", err)
	}

	// other_file.md
	err = os.WriteFile(filepath.Join(repoPath, "other_file.md"), []byte("This is another file."), 0644)
	if err != nil {
		t.Fatalf("Failed to write other_file.md: %v", err)
	}

	// Add and commit files to establish a baseline
	addCmd := exec.Command("git", "add", ".")
	addCmd.Dir = repoPath
	err = addCmd.Run()
	if err != nil {
		t.Fatalf("Failed to git add: %v", err)
	}

	commitCmd := exec.Command("git", "commit", "-m", "Initial commit")
	commitCmd.Dir = repoPath
	err = commitCmd.Run()
	if err != nil {
		t.Fatalf("Failed to git commit: %v", err)
	}

	// Create a new branch 'dev'
	branchCmd := exec.Command("git", "checkout", "-b", "dev")
	branchCmd.Dir = repoPath
	err = branchCmd.Run()
	if err != nil {
		t.Fatalf("Failed to create dev branch: %v", err)
	}

	// Modify a file on the 'dev' branch
	err = os.WriteFile(filepath.Join(policyDir, "policy1.perm"), []byte("modified policy content for policy1.txt"), 0644)
	if err != nil {
		t.Fatalf("Failed to modify policy1.perm: %v", err)
	}

	// Add and commit the change on 'dev' branch
	addCmd = exec.Command("git", "add", filepath.Join("policies", "policy1.perm"))
	addCmd.Dir = repoPath
	err = addCmd.Run()
	if err != nil {
		t.Fatalf("Failed to git add modified file: %v", err)
	}

	commitCmd = exec.Command("git", "commit", "-m", "Modify policy1.perm on dev")
	commitCmd.Dir = repoPath
	err = commitCmd.Run()
	if err != nil {
		t.Fatalf("Failed to git commit modified file: %v", err)
	}

	// Checkout back to main branch
	checkoutCmd := exec.Command("git", "checkout", "main")
	checkoutCmd.Dir = repoPath
	err = checkoutCmd.Run()
	if err != nil {
		t.Fatalf("Failed to checkout main branch: %v", err)
	}
}

func TestRealGitRepo_GetChangedFiles(t *testing.T) {
	// Setup a temporary directory for the test repo
	tempDir, err := os.MkdirTemp("", "git_repo_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir) // Clean up

	createDummyGitRepo(t, tempDir)

	repo := NewRealGitRepo(tempDir)

	t.Run("NoChanges", func(t *testing.T) {
		// On main branch, no changes compared to HEAD of main
		changedFiles, err := repo.GetChangedFiles("main")
		if err != nil {
			t.Fatalf("GetChangedFiles (main) returned error: %v", err)
		}
		if len(changedFiles) != 0 {
			t.Errorf("Expected 0 changed files on main, got %d: %v", len(changedFiles), changedFiles)
		}
	})

	t.Run("ChangesOnDevBranch", func(t *testing.T) {
		// Diffing 'main' against 'dev' should show changes
		// This requires comparing two different states, which `git diff <branch>` does implicitly
		// if it's run on a repo that has diverged.
		// For `git diff --name-only branch`, it shows files that differ between the working tree and `branch`.
		// If we are on 'main', and `dev` has changes, `git diff dev` will show changes
		// from `dev`'s perspective relative to the common ancestor with `main` (if any).
		// A more precise test is comparing two specific commits or branches.
		// For now, let's assume `git diff <branch>` compares the current HEAD to that branch.
		// However, `git diff --name-only dev` on the main branch will show files unique to `dev` or modified in `dev`.
		// If on 'main' branch, `git diff dev` shows files that changed *since the common ancestor of main and dev*.
		// This is a bit tricky. A more explicit way is `git diff main..dev`.
		// The current implementation of `GetChangedFiles` uses `git diff <branch>`. This typically shows
		// differences between the current HEAD and `<branch>`.

		// Let's ensure the test setup is accurate. If we checkout 'main', and 'dev' has modified files,
		// `git diff dev` will list files that are different between `main` and `dev`.
		// Let's test this scenario.
		cmdCheckoutMain := exec.Command("git", "checkout", "main")
		cmdCheckoutMain.Dir = tempDir
		err := cmdCheckoutMain.Run()
		if err != nil {
			t.Fatalf("Failed to checkout main for testing: %v", err)
		}

		changedFiles, err := repo.GetChangedFiles("dev")
		if err != nil {
			t.Fatalf("GetChangedFiles (dev) returned error: %v", err)
		}

		expectedFiles := []string{filepath.Join("policies", "policy1.perm")}
		// Sort for consistent comparison
		// sort.Strings(changedFiles)
		// sort.Strings(expectedFiles)

		// Simple check for presence of the modified file
		found := false
		for _, f := range changedFiles {
			if f == filepath.Join("policies", "policy1.perm") {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected to find '%s' in changed files, got: %v", filepath.Join("policies", "policy1.perm"), changedFiles)
		}
	})

	t.Run("UnknownBranch", func(t *testing.T) {
		_, err := repo.GetChangedFiles("nonexistent-branch")
		if err == nil {
			t.Fatal("Expected an error for unknown branch, but got nil")
		}
		if !strings.Contains(err.Error(), "git branch 'nonexistent-branch' not found") {
			t.Errorf("Expected error message about unknown branch, got: %v", err)
		}
	})
}

func TestRealGitRepo_ReadFileContent(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "git_repo_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	createDummyGitRepo(t, tempDir)

	repo := NewRealGitRepo(tempDir)

	t.Run("ReadFileFromMainBranch", func(t *testing.T) {
		// Read policy1.perm from main branch
		content, err := repo.ReadFileContent("main", filepath.Join("policies", "policy1.perm"))
		if err != nil {
			t.Fatalf("ReadFileContent (main) returned error: %v", err)
		}
		expectedContent := "policy content for policy1.txt"
		if content != expectedContent {
			t.Errorf("Expected content '%s', got '%s'", expectedContent, content)
		}

		// Read policy2.rego from main branch
		content, err = repo.ReadFileContent("main", filepath.Join("policies", "policy2.rego"))
		if err != nil {
			t.Fatalf("ReadFileContent (main) returned error: %v", err)
		}
		expectedContent = "policy content for policy2.rego"
		if content != expectedContent {
			t.Errorf("Expected content '%s', got '%s'", expectedContent, content)
		}
	})

	t.Run("ReadFileFromDevBranch", func(t *testing.T) {
		// Read modified policy1.perm from dev branch
		content, err := repo.ReadFileContent("dev", filepath.Join("policies", "policy1.perm"))
		if err != nil {
			t.Fatalf("ReadFileContent (dev) returned error: %v", err)
		}
		expectedContent := "modified policy content for policy1.txt"
		if content != expectedContent {
			t.Errorf("Expected content '%s', got '%s'", expectedContent, content)
		}
	})

	t.Run("FileNotFound", func(t *testing.T) {
		// Try to read a file that does not exist
		_, err := repo.ReadFileContent("main", filepath.Join("policies", "nonexistent.perm"))
		if err == nil {
			t.Fatal("Expected an error for file not found, but got nil")
		}
		if !strings.Contains(err.Error(), "file 'policies/nonexistent.perm' not found in branch 'main'") {
			t.Errorf("Expected error message about file not found, got: %v", err)
		}
	})

	t.Run("UnknownBranchForRead", func(t *testing.T) {
		// Try to read from an unknown branch
		_, err := repo.ReadFileContent("nonexistent-branch", filepath.Join("policies", "policy1.perm"))
		if err == nil {
			t.Fatal("Expected an error for unknown branch, but got nil")
		}
		if !strings.Contains(err.Error(), "git show command failed for file 'policies/policy1.perm' in branch 'nonexistent-branch'") {
			t.Errorf("Expected error message about unknown branch, got: %v", err)
		}
	})
}
