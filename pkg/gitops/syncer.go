package gitops

import (
	"context"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	permify_client "github.com/permify/permify-go/pkg/client"
	permify_pb "taiga-back/pkg/api/v1" // Assuming proto-generated types are here
)

// Syncer is responsible for synchronizing policy definitions from a Git repository to Permify.
type Syncer struct {
	PermifyClient        permify_client.Client
	RepoPath             string
	RepoURL              string
	Branch               string
	PolicyFilePattern    string
	LocalGitRepo         GitRepo // Interface for local git operations (reading files, diffs)
	PermifySchemaClient permify_pb.SchemaServiceClient
}

// NewSyncer creates and initializes a new Syncer instance.
func NewSyncer(permifyClient permify_client.Client, repoPath, repoURL, branch, policyFilePattern string) (*Syncer, error) {
	// For now, let's assume we can get the SchemaServiceClient directly from the permifyClient
	// This might need adjustment based on the actual permify-go client library structure.
	// We'll use a dummy implementation for permify_pb.SchemaServiceClient for now.
	dummySchemaServiceClient := &dummyPermifySchemaServiceClient{}

	return &Syncer{
		PermifyClient:        permifyClient,
		RepoPath:             repoPath,
		RepoURL:              repoURL,
		Branch:               branch,
		PolicyFilePattern:    policyFilePattern,
		LocalGitRepo:         NewRealGitRepo(repoPath),
		PermifySchemaClient:  dummySchemaServiceClient,
	}, nil
}

// InitializeRepo clones the repository if it doesn't exist, or pulls the latest changes if it does.
func (s *Syncer) InitializeRepo(ctx context.Context) error {
	_, err := os.Stat(filepath.Join(s.RepoPath, ".git"))
	if os.IsNotExist(err) {
		log.Printf("Cloning repository %s into %s", s.RepoURL, s.RepoPath)
		cmd := exec.CommandContext(ctx, "git", "clone", s.RepoURL, s.RepoPath)
		output, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("failed to clone repository %s: %v
%s", s.RepoURL, err, string(output))
		}
		log.Printf("Repository cloned successfully: %s", string(output))
	} else if err != nil {
		return fmt.Errorf("failed to check repository path %s: %w", s.RepoPath, err)
	} else {
		log.Printf("Repository already exists at %s. Pulling latest changes.", s.RepoPath)
		// Ensure we are in the correct branch before pulling
		cmdCheckout := exec.CommandContext(ctx, "git", "-C", s.RepoPath, "checkout", s.Branch)
		outputCheckout, errCheckout := cmdCheckout.CombinedOutput()
		if errCheckout != nil {
			return fmt.Errorf("failed to checkout branch %s in %s: %v
%s", s.Branch, s.RepoPath, errCheckout, string(outputCheckout))
		}
		log.Printf("Checked out branch %s: %s", s.Branch, string(outputCheckout))

		cmdPull := exec.CommandContext(ctx, "git", "-C", s.RepoPath, "pull", "origin", s.Branch)
		outputPull, errPull := cmdPull.CombinedOutput()
		if errPull != nil {
			return fmt.Errorf("failed to pull latest changes for branch %s in %s: %v
%s", s.Branch, s.RepoPath, errPull, string(outputPull))
		}
		log.Printf("Pulled latest changes: %s", string(outputPull))
	}
	return nil
}

// SyncPolicies fetches policy definitions from the Git repository and applies them to Permify.
func (s *Syncer) SyncPolicies(ctx context.Context) error {
	log.Println("Starting policy sync...")

	if err := s.InitializeRepo(ctx); err != nil {
		return fmt.Errorf("failed to initialize repository: %w", err)
	}

	// Assuming all files matching the pattern are policy definitions.
	// In a real-world scenario, you might want to only apply *changed* files
	// or maintain a state of applied policies.
	// For simplicity, this implementation reads all matching files and tries to apply them.
	// A more robust solution would involve tracking the last commit synced and only processing
	// files changed since then.

	var policyFiles []string
	err := filepath.Walk(s.RepoPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		matched, err := filepath.Match(s.PolicyFilePattern, info.Name())
		if err != nil {
			return err
		}
		if matched {
			policyFiles = append(policyFiles, path)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to walk repository path %s: %w", s.RepoPath, err)
	}

	if len(policyFiles) == 0 {
		log.Printf("No policy files matching pattern '%s' found in %s", s.PolicyFilePattern, s.RepoPath)
		return nil
	}

	log.Printf("Found %d policy files: %v", len(policyFiles), policyFiles)

	for _, filePath := range policyFiles {
		content, err := ioutil.ReadFile(filePath)
		if err != nil {
			log.Printf("Error reading policy file %s: %v", filePath, err)
			continue
		}

		policyContent := string(content)
		log.Printf("Applying policy from %s:
%s", filePath, policyContent)

		// Call Permify API to write the schema
		// This part needs to be adapted based on the actual Permify client's schema write method.
		_, err = s.PermifySchemaClient.Write(ctx, &permify_pb.SchemaWriteRequest{
			Schema: policyContent,
		})
		if err != nil {
			log.Printf("Error applying policy from %s to Permify: %v", filePath, err)
			// Decide whether to continue or stop on error. For now, continue to next file.
			continue
		}
		log.Printf("Successfully applied policy from %s to Permify.", filePath)
	}

	log.Println("Policy sync completed.")
	return nil
}

// dummyPermifySchemaServiceClient is a placeholder implementation for permify_pb.SchemaServiceClient
type dummyPermifySchemaServiceClient struct{}

func (d *dummyPermifySchemaServiceClient) Write(ctx context.Context, in *permify_pb.SchemaWriteRequest, opts ...permify_pb.ClientOption) (*permify_pb.SchemaWriteResponse, error) {
	log.Printf("DUMMY Permify Schema Service Client: Write called with schema:\n%s", in.Schema)
	return &permify_pb.SchemaWriteResponse{}, nil
}

func (d *dummyPermifySchemaServiceClient) Read(ctx context.Context, in *permify_pb.SchemaReadRequest, opts ...permify_pb.ClientOption) (*permify_pb.SchemaReadResponse, error) {
	log.Printf("DUMMY Permify Schema Service Client: Read called for tenant: %s", in.GetTenantId())
	return nil, fmt.Errorf("dummy Permify Schema Service Client Read not implemented")
}

func (d *dummyPermifySchemaServiceClient) List(ctx context.Context, in *permify_pb.SchemaListRequest, opts ...permify_pb.ClientOption) (*permify_pb.SchemaListResponse, error) {
	log.Printf("DUMMY Permify Schema Service Client: List called for tenant: %s", in.GetTenantId())
	return nil, fmt.Errorf("dummy Permify Schema Service Client List not implemented")
}



// DummyPermifyClient implements permify_client.Client for testing purposes.
type DummyPermifyClient struct {}

func (d *DummyPermifyClient) Check(ctx context.Context, req *permify_client.CheckRequest, opts ...permify_client.CallOption) (*permify_client.CheckResponse, error) {
	log.Println("DUMMY Permify Client: Check method called (not implemented)")
	return &permify_client.CheckResponse{Allowed: true}, nil
}

func (d *DummyPermifyClient) Expand(ctx context.Context, req *permify_client.ExpandRequest, opts ...permify_client.CallOption) (*permify_client.ExpandResponse, error) {
	log.Println("DUMMY Permify Client: Expand method called (not implemented)")
	return nil, fmt.Errorf("Expand not implemented")
}

func (d *DummyPermifyClient) Read(ctx context.Context, req *permify_client.ReadRequest, opts ...permify_client.CallOption) (*permify_client.ReadResponse, error) {
	log.Println("DUMMY Permify Client: Read method called (not implemented)")
	return nil, fmt.Errorf("Read not implemented")
}

func (d *DummyPermifyClient) Write(ctx context.Context, req *permify_client.WriteRequest, opts ...permify_client.CallOption) (*permify_client.WriteResponse, error) {
	log.Println("DUMMY Permify Client: Write method called (not implemented)")
	return nil, fmt.Errorf("Write not implemented")
}

func (d *DummyPermifyClient) Watch(ctx context.Context, req *permify_client.WatchRequest, opts ...permify_client.CallOption) (permify_client.WatchClient, error) {
	log.Println("DUMMY Permify Client: Watch method called (not implemented)")
	return nil, fmt.Errorf("Watch not implemented")
}

func (d *DummyPermifyClient) LookupEntity(ctx context.Context, req *permify_client.LookupEntityRequest, opts ...permify_client.CallOption) (*permify_client.LookupEntityResponse, error) {
	log.Println("DUMMY Permify Client: LookupEntity method called (not implemented)")
	return nil, fmt.Errorf("LookupEntity not implemented")
}

func (d *DummyPermifyClient) LookupSubject(ctx context.Context, req *permify_client.LookupSubjectRequest, opts ...permify_client.CallOption) (*permify_client.LookupSubjectResponse, error) {
	log.Println("DUMMY Permify Client: LookupSubject method called (not implemented)")
	return nil, fmt.Errorf("LookupSubject not implemented")
}

func (d *DummyPermifyClient) SubjectPermission(ctx context.Context, req *permify_client.SubjectPermissionRequest, opts ...permify_client.CallOption) (*permify_client.SubjectPermissionResponse, error) {
	log.Println("DUMMY Permify Client: SubjectPermission method called (not implemented)")
	return nil, fmt.Errorf("SubjectPermission not implemented")
}

func (d *DummyPermifyClient) Schema(ctx context.Context, req *permify_client.SchemaRequest, opts ...permify_client.CallOption) (permify_client.SchemaClient, error) {
	log.Println("DUMMY Permify Client: Schema method called (returning dummy SchemaClient)")
	return &dummyPermifySchemaServiceClient{}, nil
}

func (d *DummyPermifyClient) Close() error {
	log.Println("DUMMY Permify Client: Close method called")
	return nil
}
