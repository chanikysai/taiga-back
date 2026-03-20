package gitops

import (
	"errors"
	"testing"
)

// MockPermifyClient is a mock implementation of the Permify client for testing.
type MockPermifyClient struct {
	ApplyPolicyCalls int
	ApplyPolicyFunc  func(policyFile string) error
}

func (m *MockPermifyClient) ApplyPolicy(policyFile string) error {
	m.ApplyPolicyCalls++
	if m.ApplyPolicyFunc != nil {
		return m.ApplyPolicyFunc(policyFile)
	}
	return nil
}

// MockGitRepo is a mock implementation of a Git repository for testing.
type MockGitRepo struct {
	GetChangedFilesCalls int
	GetChangedFilesFunc  func(branch string) ([]string, error)
	ReadFileContentCalls int
	ReadFileContentFunc  func(filePath string) (string, error)
}

func (m *MockGitRepo) GetChangedFiles(branch string) ([]string, error) {
	m.GetChangedFilesCalls++
	if m.GetChangedFilesFunc != nil {
		return m.GetChangedFilesFunc(branch)
	}
	return nil, nil
}

func (m *MockGitRepo) ReadFileContent(filePath string) (string, error) {
	m.ReadFileContentCalls++
	if m.ReadFileContentFunc != nil {
		return m.ReadFileContentFunc(filePath)
	}
	return "", nil
}

func TestSyncer_Sync_HappyPath(t *testing.T) {
	mockPermifyClient := &MockPermifyClient{
		ApplyPolicyFunc: func(policyFile string) error {
			// Expecting specific content for a valid policy file
			if policyFile == "policy content for policy1.txt" {
				return nil
			}
			t.Errorf("ApplyPolicy called with unexpected policy content: %s", policyFile)
			return errors.New("unexpected policy content")
		},
	}

	mockGitRepo := &MockGitRepo{
		GetChangedFilesFunc: func(branch string) ([]string, error) {
			if branch == "main" {
				return []string{"policies/policy1.txt", "other_file.md"}, nil
			}
			t.Errorf("GetChangedFiles called with unexpected branch: %s", branch)
			return nil, errors.New("unexpected branch")
		},
		ReadFileContentFunc: func(filePath string) (string, error) {
			if filePath == "policies/policy1.txt" {
				return "policy content for policy1.txt", nil // Simulate reading policy file
			}
			t.Errorf("ReadFileContent called with unexpected file path: %s", filePath)
			return "", errors.New("file not found")
		},
	}

	syncer := NewSyncer(mockPermifyClient, mockGitRepo, "policies/", "main")

	err := syncer.Sync()
	if err != nil {
		t.Fatalf("Sync() returned an error: %v", err)
	}

	if mockGitRepo.GetChangedFilesCalls != 1 {
		t.Errorf("Expected GetChangedFiles to be called 1 time, got %d", mockGitRepo.GetChangedFilesCalls)
	}
	if mockGitRepo.ReadFileContentCalls != 1 {
		t.Errorf("Expected ReadFileContent to be called 1 time, got %d", mockGitRepo.ReadFileContentCalls)
	}
	if mockPermifyClient.ApplyPolicyCalls != 1 {
		t.Errorf("Expected ApplyPolicy to be called 1 time, got %d", mockPermifyClient.ApplyPolicyCalls)
	}
}

func TestSyncer_Sync_NoChanges(t *testing.T) {
	mockPermifyClient := &MockPermifyClient{
		ApplyPolicyFunc: func(policyFile string) error {
			t.Errorf("ApplyPolicy should not be called when there are no changes")
			return errors.New("unexpected call")
		},
	}

	mockGitRepo := &MockGitRepo{
		GetChangedFilesFunc: func(branch string) ([]string, error) {
			if branch == "main" {
				return []string{"some_other_file.txt"}, nil // Non-policy file
			}
			t.Errorf("GetChangedFiles called with unexpected branch: %s", branch)
			return nil, errors.New("unexpected branch")
		},
		// ReadFileContent should not be called if no policy files are detected
	}

	syncer := NewSyncer(mockPermifyClient, mockGitRepo, "policies/", "main")

	err := syncer.Sync()
	if err != nil {
		t.Fatalf("Sync() returned an error: %v", err)
	}

	if mockGitRepo.GetChangedFilesCalls != 1 {
		t.Errorf("Expected GetChangedFiles to be called 1 time, got %d", mockGitRepo.GetChangedFilesCalls)
	}
	if mockGitRepo.ReadFileContentCalls != 0 {
		t.Errorf("Expected ReadFileContent to be called 0 times, got %d", mockGitRepo.ReadFileContentCalls)
	}
	if mockPermifyClient.ApplyPolicyCalls != 0 {
		t.Errorf("Expected ApplyPolicy to be called 0 times, got %d", mockPermifyClient.ApplyPolicyCalls)
	}
}

func TestSyncer_Sync_GitError(t *testing.T) {
	gitErr := errors.New("failed to get changed files from Git")
	mockGitRepo := &MockGitRepo{
		GetChangedFilesFunc: func(branch string) ([]string, error) {
			return nil, gitErr
		},
	}

	// Permify client should not be called if Git fails
	mockPermifyClient := &MockPermifyClient{}

	syncer := NewSyncer(mockPermifyClient, mockGitRepo, "policies/", "main")

	err := syncer.Sync()
	if err == nil {
		t.Fatal("Sync() expected to return an error, but got nil")
	}
	if !errors.Is(err, gitErr) {
		t.Errorf("Expected error to be %v, got %v", gitErr, err)
	}

	if mockGitRepo.GetChangedFilesCalls != 1 {
		t.Errorf("Expected GetChangedFiles to be called 1 time, got %d", mockGitRepo.GetChangedFilesCalls)
	}
	if mockPermifyClient.ApplyPolicyCalls != 0 {
		t.Errorf("Expected ApplyPolicy to be called 0 times, got %d", mockPermifyClient.ApplyPolicyCalls)
	}
}

func TestSyncer_Sync_PermifyError(t *testing.T) {
	permifyErr := errors.New("failed to apply policy to Permify")
	mockPermifyClient := &MockPermifyClient{
		ApplyPolicyFunc: func(policyFile string) error {
			return permifyErr
		},
	}

	mockGitRepo := &MockGitRepo{
		GetChangedFilesFunc: func(branch string) ([]string, error) {
			if branch == "main" {
				return []string{"policies/policy1.txt"}, nil
			}
			t.Errorf("GetChangedFiles called with unexpected branch: %s", branch)
			return nil, errors.New("unexpected branch")
		},
		ReadFileContentFunc: func(filePath string) (string, error) {
			if filePath == "policies/policy1.txt" {
				return "policy content for policy1.txt", nil
			}
			t.Errorf("ReadFileContent called with unexpected file path: %s", filePath)
			return "", errors.New("file not found")
		},
	}

	syncer := NewSyncer(mockPermifyClient, mockGitRepo, "policies/", "main")

	err := syncer.Sync()
	if err == nil {
		t.Fatal("Sync() expected to return an error, but got nil")
	}
	if !errors.Is(err, permifyErr) {
		t.Errorf("Expected error to be %v, got %v", permifyErr, err)
	}

	if mockGitRepo.GetChangedFilesCalls != 1 {
		t.Errorf("Expected GetChangedFiles to be called 1 time, got %d", mockGitRepo.GetChangedFilesCalls)
	}
	if mockGitRepo.ReadFileContentCalls != 1 {
		t.Errorf("Expected ReadFileContent to be called 1 time, got %d", mockGitRepo.ReadFileContentCalls)
	}
	if mockPermifyClient.ApplyPolicyCalls != 1 {
		t.Errorf("Expected ApplyPolicy to be called 1 time, got %d", mockPermifyClient.ApplyPolicyCalls)
	}
}

func TestSyncer_Sync_ReadFileError(t *testing.T) {
	readFileErr := errors.New("failed to read policy file")
	mockGitRepo := &MockGitRepo{
		GetChangedFilesFunc: func(branch string) ([]string, error) {
			if branch == "main" {
				return []string{"policies/policy1.txt", "policies/policy2.txt"}, nil
			}
			t.Errorf("GetChangedFiles called with unexpected branch: %s", branch)
			return nil, errors.New("unexpected branch")
		},
		ReadFileContentFunc: func(filePath string) (string, error) {
			if filePath == "policies/policy1.txt" {
				return "policy content for policy1.txt", nil
			}
			if filePath == "policies/policy2.txt" {
				return "", readFileErr // Simulate error reading policy2.txt
			}
			t.Errorf("ReadFileContent called with unexpected file path: %s", filePath)
			return "", errors.New("file not found")
		},
	}

	// Permify client should still be called for policy1.txt, but not for policy2.txt
	// The Syncer.Sync method should continue processing other files if one read fails.
	// If we want to return an error when any ReadFileContent fails, we need to adjust Syncer.Sync.
	// For now, let's assume it warns and continues.
	// A more robust test would assert that policy1.txt was applied and policy2.txt was not.
	// However, given the current Syncer.Sync logs a warning and continues,
	// we'll test that ApplyPolicy is called for the one that succeeded.

	// Mocking PermifyClient to only expect one call for policy1.txt
	mockPermifyClient := &MockPermifyClient{
		ApplyPolicyFunc: func(policyFile string) error {
			if policyFile == "policy content for policy1.txt" {
				return nil // Success for the first policy
			}
			t.Errorf("ApplyPolicy called with unexpected policy content: %s", policyFile)
			return errors.New("unexpected policy content")
		},
	}

	syncer := NewSyncer(mockPermifyClient, mockGitRepo, "policies/", "main")

	err := syncer.Sync()
	if err != nil {
		// The current implementation logs a warning but returns nil if other policies can be applied.
		// If the requirement is to fail on any read error, this test needs adjustment.
		// For now, we expect no error from Sync() itself, as one policy succeeded.
		t.Errorf("Sync() returned an unexpected error: %v", err)
	}

	if mockGitRepo.GetChangedFilesCalls != 1 {
		t.Errorf("Expected GetChangedFiles to be called 1 time, got %d", mockGitRepo.GetChangedFilesCalls)
	}
	if mockGitRepo.ReadFileContentCalls != 2 {
		t.Errorf("Expected ReadFileContent to be called 2 times, got %d", mockGitRepo.ReadFileContentCalls)
	}
	if mockPermifyClient.ApplyPolicyCalls != 1 {
		t.Errorf("Expected ApplyPolicy to be called 1 time, got %d", mockPermifyClient.ApplyPolicyCalls)
	}
}
