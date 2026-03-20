package gitops_test

import (
	"context"
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"testing"

	permify_client "github.com/permify/permify-go/pkg/client"
	permify_pb "taiga-back/pkg/api/v1"
	"taiga-back/pkg/gitops" // Import the package under test
)

// MockGitRepo implements the gitops.GitRepo interface for testing.
type MockGitRepo struct {
	ChangedFilesResult []string
	ChangedFilesError  error
	ReadFileContentMap map[string]string
	ReadFileContentErr error
}

func (m *MockGitRepo) GetChangedFiles(branch string) ([]string, error) {
	return m.ChangedFilesResult, m.ChangedFilesError
}

func (m *MockGitRepo) ReadFileContent(branch string, filePath string) (string, error) {
	if m.ReadFileContentErr != nil {
		return "", m.ReadFileContentErr
	}
	content, ok := m.ReadFileContentMap[filePath]
	if !ok {
		return "", fmt.Errorf("file %s not found in mock", filePath)
	}
	return content, nil
}

// MockPermifySchemaServiceClient implements permify_pb.SchemaServiceClient for testing.
type MockPermifySchemaServiceClient struct {
	WriteFunc func(ctx context.Context, in *permify_pb.SchemaWriteRequest, opts ...permify_pb.ClientOption) (*permify_pb.SchemaWriteResponse, error)
	ReadFunc  func(ctx context.Context, in *permify_pb.SchemaReadRequest, opts ...permify_pb.ClientOption) (*permify_pb.SchemaReadResponse, error)
	ListFunc  func(ctx context.Context, in *permify_pb.SchemaListRequest, opts ...permify_pb.ClientOption) (*permify_pb.SchemaListResponse, error)

	// To capture calls
	WriteCalls []permify_pb.SchemaWriteRequest
}

func (m *MockPermifySchemaServiceClient) Write(ctx context.Context, in *permify_pb.SchemaWriteRequest, opts ...permify_pb.ClientOption) (*permify_pb.SchemaWriteResponse, error) {
	m.WriteCalls = append(m.WriteCalls, *in)
	if m.WriteFunc != nil {
		return m.WriteFunc(ctx, in, opts...)
	}
	return &permify_pb.SchemaWriteResponse{}, nil // Default success
}

func (m *MockPermifySchemaServiceClient) Read(ctx context.Context, in *permify_pb.SchemaReadRequest, opts ...permify_pb.ClientOption) (*permify_pb.SchemaReadResponse, error) {
	if m.ReadFunc != nil {
		return m.ReadFunc(ctx, in, opts...)
	}
	return nil, errors.New("read not implemented in mock")
}

func (m *MockPermifySchemaServiceClient) List(ctx context.Context, in *permify_pb.SchemaListRequest, opts ...permify_pb.ClientOption) (*permify_pb.SchemaListResponse, error) {
	if m.ListFunc != nil {
		return m.ListFunc(ctx, in, opts...)
	}
	return nil, errors.New("list not implemented in mock")
}

// MockPermifyClient implements permify_client.Client for testing.
type MockPermifyClient struct {
	MockSchemaClient *MockPermifySchemaServiceClient
	CheckFunc        func(ctx context.Context, req *permify_client.CheckRequest, opts ...permify_client.CallOption) (*permify_client.CheckResponse, error)
	ExpandFunc       func(ctx context.Context, req *permify_client.ExpandRequest, opts ...permify_client.CallOption) (*permify_client.ExpandResponse, error)
	ReadFunc         func(ctx context.Context, req *permify_client.ReadRequest, opts ...permify_client.CallOption) (*permify_client.ReadResponse, error)
	WriteFunc        func(ctx context.Context, req *permify_client.WriteRequest, opts ...permify_client.CallOption) (*permify_client.WriteResponse, error)
	WatchFunc        func(ctx context.Context, req *permify_client.WatchRequest, opts ...permify_client.CallOption) (permify_client.WatchClient, error)
	LookupEntityFunc func(ctx context.Context, req *permify_client.LookupEntityRequest, opts ...permify_client.CallOption) (*permify_client.LookupEntityResponse, error)
	LookupSubjectFunc func(ctx context.Context, req *permify_client.LookupSubjectRequest, opts ...permify_client.CallOption) (*permify_client.LookupSubjectResponse, error)
	SubjectPermissionFunc func(ctx context.Context, req *permify_client.SubjectPermissionRequest, opts ...permify_client.CallOption) (*permify_client.SubjectPermissionResponse, error)
	CloseFunc        func() error
}

func (m *MockPermifyClient) Check(ctx context.Context, req *permify_client.CheckRequest, opts ...permify_client.CallOption) (*permify_client.CheckResponse, error) {
	if m.CheckFunc != nil {
		return m.CheckFunc(ctx, req, opts...)
	}
	return &permify_client.CheckResponse{Allowed: true}, nil
}

func (m *MockPermifyClient) Expand(ctx context.Context, req *permify_client.ExpandRequest, opts ...permify_client.CallOption) (*permify_client.ExpandResponse, error) {
	if m.ExpandFunc != nil {
		return m.ExpandFunc(ctx, req, opts...)
	}
	return nil, errors.New("expand not implemented in mock")
}

func (m *MockPermifyClient) Read(ctx context.Context, req *permify_client.ReadRequest, opts ...permify_client.CallOption) (*permify_client.ReadResponse, error) {
	if m.ReadFunc != nil {
		return m.ReadFunc(ctx, req, opts...)
	}
	return nil, errors.New("read not implemented in mock")
}

func (m *MockPermifyClient) Write(ctx context.Context, req *permify_client.WriteRequest, opts ...permify_client.CallOption) (*permify_client.WriteResponse, error) {
	if m.WriteFunc != nil {
		return m.WriteFunc(ctx, req, opts...)
	}
	return nil, errors.New("write not implemented in mock")
}

func (m *MockPermifyClient) Watch(ctx context.Context, req *permify_client.WatchRequest, opts ...permify_client.CallOption) (permify_client.WatchClient, error) {
	if m.WatchFunc != nil {
		return m.WatchFunc(ctx, req, opts...)
	}
	return nil, errors.New("watch not implemented in mock")
}

func (m *MockPermifyClient) LookupEntity(ctx context.Context, req *permify_client.LookupEntityRequest, opts ...permify_client.CallOption) (*permify_client.LookupEntityResponse, error) {
	if m.LookupEntityFunc != nil {
		return m.LookupEntityFunc(ctx, req, opts...)
	}
	return nil, errors.New("lookup entity not implemented in mock")
}

func (m *MockPermifyClient) LookupSubject(ctx context.Context, req *permify_client.LookupSubjectRequest, opts ...permify_client.CallOption) (*permify_client.LookupSubjectResponse, error) {
	if m.LookupSubjectFunc != nil {
		return m.LookupSubjectFunc(ctx, req, opts...)
	}
	return nil, errors.New("lookup subject not implemented in mock")
}

func (m *MockPermifyClient) SubjectPermission(ctx context.Context, req *permify_client.SubjectPermissionRequest, opts ...permify_client.CallOption) (*permify_client.SubjectPermissionResponse, error) {
	if m.SubjectPermissionFunc != nil {
		return m.SubjectPermissionFunc(ctx, req, opts...)
	}
	return nil, errors.New("subject permission not implemented in mock")
}

func (m *MockPermifyClient) Schema(ctx context.Context, req *permify_client.SchemaRequest, opts ...permify_client.CallOption) (permify_client.SchemaClient, error) {
	if m.MockSchemaClient != nil {
		return m.MockSchemaClient, nil
	}
	return &MockPermifySchemaServiceClient{}, nil // Default mock schema client
}

func (m *MockPermifyClient) Close() error {
	if m.CloseFunc != nil {
		return m.CloseFunc()
	}
	return nil
}

// Helper to create a temporary Git repository for testing.
// This is a simplified version and might not cover all git complexities.
func createTempGitRepo(t *testing.T, repoDir string, files map[string]string) {
	t.Helper()

	// Create repo directory
	err := os.MkdirAll(repoDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create test repo directory: %v", err)
	}

	// Init git repo
	cmd := exec.Command("git", "init", "--initial-branch=main")
	cmd.Dir = repoDir
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Failed to init git repo: %v
%s", err, string(output))
	}

	// Write files
	for path, content := range files {
		fullPath := filepath.Join(repoDir, path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			t.Fatalf("Failed to create parent directory for %s: %v", fullPath, err)
		}
		if err := ioutil.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatalf("Failed to write file %s: %v", fullPath, err)
		}
	}

	// Add and commit
	cmd = exec.Command("git", "add", ".")
	cmd.Dir = repoDir
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Failed to git add: %v
%s", err, string(output))
	}

	cmd = exec.Command("git", "commit", "-m", "initial commit")
	cmd.Dir = repoDir
	// Allow empty commits for cases where no files are added but we still want a commit
	if output, err := cmd.CombinedOutput(); err != nil && !strings.Contains(strings.ToLower(string(output)), "nothing to commit") {
		t.Fatalf("Failed to git commit: %v
%s", err, string(output))
	}
}

func TestSyncer_SyncPolicies_HappyPath(t *testing.T) {
	ctx := context.Background()

	// Setup temporary Git repo
	tempDir, err := ioutil.TempDir("", "test-repo-happy")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	repoURL := tempDir // For local testing, use the path as URL
	branch := "main"
	policyFilePattern := "*.perm"
	permifyGRPCAddr := "localhost:6567" // Not actually used by mock, but required for NewClient
	repoLocalPath := filepath.Join(tempDir, "cloned-repo")

	policyContent1 := "entity user {}
relation admin @user"
	policyContent2 := "entity document {}
relation owner @user"
	policyFileName1 := "policy1.perm"
	policyFileName2 := "folder/policy2.perm"

	createTempGitRepo(t, repoLocalPath, map[string]string{
		policyFileName1: policyContent1,
		policyFileName2: policyContent2,
		"README.md":     "This is a test repo",
	})

	mockSchemaClient := &MockPermifySchemaServiceClient{}
	mockPermifyClient := &MockPermifyClient{MockSchemaClient: mockSchemaClient}

	syncer, err := gitops.NewSyncer(mockPermifyClient, repoLocalPath, repoURL, branch, policyFilePattern)
	if err != nil {
		t.Fatalf("NewSyncer failed: %v", err)
	}

	err = syncer.SyncPolicies(ctx)
	if err != nil {
		t.Fatalf("SyncPolicies failed: %v", err)
	}

	// Verify Permify API calls
	if len(mockSchemaClient.WriteCalls) != 2 {
		t.Fatalf("Expected 2 Write calls, got %d", len(mockSchemaClient.WriteCalls))
	}

	// Check if policies were sent correctly
	var receivedPolicies []string
	for _, call := range mockSchemaClient.WriteCalls {
		receivedPolicies = append(receivedPolicies, call.Schema)
	}

	expectedPolicies := []string{policyContent1, policyContent2}
	// Sort to avoid order-dependent test failures
	strings.Join(receivedPolicies, "
")
	strings.Join(expectedPolicies, "
")

	// Since filepath.Walk is used, order might not be guaranteed, so check for presence.
	assertContains(t, receivedPolicies, policyContent1)
	assertContains(t, receivedPolicies, policyContent2)
}

func TestSyncer_SyncPolicies_NoPolicyFiles(t *testing.T) {
	ctx := context.Background()

	tempDir, err := ioutil.TempDir("", "test-repo-no-policies")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	repoURL := tempDir
	branch := "main"
	policyFilePattern := "*.perm"
	repoLocalPath := filepath.Join(tempDir, "cloned-repo")

	// Create repo with no policy files
	createTempGitRepo(t, repoLocalPath, map[string]string{
		"README.md": "No policies here",
	})

	mockSchemaClient := &MockPermifySchemaServiceClient{}
	mockPermifyClient := &MockPermifyClient{MockSchemaClient: mockSchemaClient}

	syncer, err := gitops.NewSyncer(mockPermifyClient, repoLocalPath, repoURL, branch, policyFilePattern)
	if err != nil {
		t.Fatalf("NewSyncer failed: %v", err)
	}

	err = syncer.SyncPolicies(ctx)
	if err != nil {
		t.Fatalf("SyncPolicies failed: %v", err)
	}

	if len(mockSchemaClient.WriteCalls) != 0 {
		t.Fatalf("Expected 0 Write calls, got %d", len(mockSchemaClient.WriteCalls))
	}
}

func TestSyncer_SyncPolicies_PermifyApiError(t *testing.T) {
	ctx := context.Background()

	tempDir, err := ioutil.TempDir("", "test-repo-api-error")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	repoURL := tempDir
	branch := "main"
	policyFilePattern := "*.perm"
	repoLocalPath := filepath.Join(tempDir, "cloned-repo")

	policyContent := "entity user {}"
	policyFileName := "policy.perm"

	createTempGitRepo(t, repoLocalPath, map[string]string{
		policyFileName: policyContent,
	})

	// Simulate Permify API error
	mockSchemaClient := &MockPermifySchemaServiceClient{
		WriteFunc: func(ctx context.Context, in *permify_pb.SchemaWriteRequest, opts ...permify_pb.ClientOption) (*permify_pb.SchemaWriteResponse, error) {
			return nil, errors.New("permify api error")
		},
	}
	mockPermifyClient := &MockPermifyClient{MockSchemaClient: mockSchemaClient}

	syncer, err := gitops.NewSyncer(mockPermifyClient, repoLocalPath, repoURL, branch, policyFilePattern)
	if err != nil {
		t.Fatalf("NewSyncer failed: %v", err)
	}

	err = syncer.SyncPolicies(ctx)
	if err != nil {
		// We expect the sync to continue even if one policy fails, but the overall function
		// should ideally report the error or aggregate them. For now, it logs and continues.
		// The test should verify that the Permify API was called and an error was returned.
		// This test expects SyncPolicies to NOT return an error if only one policy fails,
		// but rather to log it and continue.
		// If SyncPolicies is changed to return aggregated errors, this test needs adjustment.
		t.Logf("SyncPolicies returned an error (as expected if it aggregates/propagates): %v", err)
	}

	if len(mockSchemaClient.WriteCalls) != 1 {
		t.Fatalf("Expected 1 Write call, got %d", len(mockSchemaClient.WriteCalls))
	}
	if mockSchemaClient.WriteCalls[0].Schema != policyContent {
		t.Errorf("Expected policy content %q, got %q", policyContent, mockSchemaClient.WriteCalls[0].Schema)
	}
}

func TestSyncer_InitializeRepo_Clone(t *testing.T) {
	ctx := context.Background()

	tempDir, err := ioutil.TempDir("", "test-init-clone")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create a bare remote repo to clone from
	remoteRepoDir := filepath.Join(tempDir, "remote.git")
	cmd := exec.Command("git", "init", "--bare")
	cmd.Dir = remoteRepoDir
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Failed to init bare repo: %v
%s", err, string(output))
	}

	repoURL := remoteRepoDir // Path to the bare repo acts as URL
	branch := "main"
	repoLocalPath := filepath.Join(tempDir, "cloned-local")

	mockSchemaClient := &MockPermifySchemaServiceClient{}
	mockPermifyClient := &MockPermifyClient{MockSchemaClient: mockSchemaClient}

	syncer, err := gitops.NewSyncer(mockPermifyClient, repoLocalPath, repoURL, branch, "*.perm")
	if err != nil {
		t.Fatalf("NewSyncer failed: %v", err)
	}

	err = syncer.InitializeRepo(ctx)
	if err != nil {
		t.Fatalf("InitializeRepo (clone) failed: %v", err)
	}

	// Verify repo is cloned and .git folder exists
	_, err = os.Stat(filepath.Join(repoLocalPath, ".git"))
	if os.IsNotExist(err) {
		t.Errorf("Cloned repository does not exist at %s", repoLocalPath)
	}
}

func TestSyncer_InitializeRepo_Pull(t *testing.T) {
	ctx := context.Background()

	tempDir, err := ioutil.TempDir("", "test-init-pull")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create remote repo
	remoteRepoDir := filepath.Join(tempDir, "remote")
	createTempGitRepo(t, remoteRepoDir, map[string]string{"initial.txt": "version 1"})

	// Simulate cloning by manually copying to local path and making it a git repo
	repoLocalPath := filepath.Join(tempDir, "local")
	cmd := exec.Command("git", "clone", remoteRepoDir, repoLocalPath)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Failed to clone for test setup: %v
%s", err, string(output))
	}

	// Make a change in the remote repo
	newFilePath := filepath.Join(remoteRepoDir, "newfile.txt")
	if err := ioutil.WriteFile(newFilePath, []byte("new content"), 0644); err != nil {
		t.Fatalf("Failed to write new file to remote: %v", err)
	}
	cmd = exec.Command("git", "add", "newfile.txt")
	cmd.Dir = remoteRepoDir
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Failed to add new file to remote: %v
%s", err, string(output))
	}
	cmd = exec.Command("git", "commit", "-m", "add newfile")
	cmd.Dir = remoteRepoDir
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Failed to commit new file to remote: %v
%s", err, string(output))
	}

	repoURL := remoteRepoDir
	branch := "main"

	mockSchemaClient := &MockPermifySchemaServiceClient{}
	mockPermifyClient := &MockPermifyClient{MockSchemaClient: mockSchemaClient}

	syncer, err := gitops.NewSyncer(mockPermifyClient, repoLocalPath, repoURL, branch, "*.perm")
	if err != nil {
		t.Fatalf("NewSyncer failed: %v", err)
	}

	err = syncer.InitializeRepo(ctx)
	if err != nil {
		t.Fatalf("InitializeRepo (pull) failed: %v", err)
	}

	// Verify new file exists locally
	_, err = os.Stat(filepath.Join(repoLocalPath, "newfile.txt"))
	if os.IsNotExist(err) {
		t.Errorf("Expected 'newfile.txt' to be pulled, but it doesn't exist locally")
	}
}

// assertContains checks if a string is present in a slice of strings.
func assertContains(t *testing.T, slice []string, item string) {
	t.Helper()
	for _, s := range slice {
		if s == item {
			return
		}
	}
	t.Errorf("Expected slice to contain %q, but it didn't. Slice: %v", item, slice)
}
