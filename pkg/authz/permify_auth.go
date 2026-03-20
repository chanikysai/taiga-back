package authz

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	// Assuming Permify's Go client/SDK would be imported here.
	// This is a placeholder. The actual import path may differ.
	// For example: "github.com/permify/permify-go/pkg/client"
	// Or if it's a generated client from the proto:
	// "taiga-back/pkg/api/v1/permify_pb"
	permify_pb "taiga-back/pkg/api/v1" // Assuming proto-generated types are here
	permify_client "github.com/permify/permify-go/pkg/client" // Placeholder for actual client

	"github.com/gorilla/mux"
)

const (
	// Resource types for Permify's own administrative functions
	ResourceTypePolicy   = "policy"
	ResourceTypeRole     = "role"
	ResourceTypeGroup    = "group"
	ResourceTypeUser     = "user" // Potentially for managing users within Permify itself

	// Action names for Permify's administrative functions
	ActionCreate = "create"
	ActionRead   = "read"
	ActionUpdate = "update"
	ActionDelete = "delete"
	ActionList   = "list"
)

// PermifyAuthzChecker is responsible for checking authorization rules using Permify itself.
type PermifyAuthzChecker struct {
	client permify_client.Client // Permify client interface
	// Add other dependencies if needed, e.g., logger
}

// NewPermifyAuthzChecker creates a new instance of PermifyAuthzChecker.
// It takes a Permify client as a dependency.
func NewPermifyAuthzChecker(client permify_client.Client) *PermifyAuthzChecker {
	return &PermifyAuthzChecker{
		client: client,
	}
}

// UserInfo represents the authenticated user's identity.
// This struct should contain the necessary information to form a Permify Subject.
type UserInfo struct {
	ID   string
	Type string // e.g., "user", "service_account"
}

// GetUserInfoFromRequest is a placeholder function to extract user information
// from the http.Request. In a real application, this would parse JWT claims
// or other authentication mechanisms.
// It should return a UserInfo struct or an error if the user cannot be identified.
func GetUserInfoFromRequest(r *http.Request) (*UserInfo, error) {
	// TODO: Implement actual user info extraction from request context/headers.
	// This might involve accessing request.Context() if JWTAuthentication adds user info there,
	// or parsing JWT claims directly if available on the request.
	// For now, we'll use a dummy user for demonstration.
	// In a real scenario, this would likely come from authenticated user object
	// that JWTAuthentication attached to the request.
	log.Println("Warning: Using dummy user info for authorization check. Implement GetUserInfoFromRequest.")

	// Example of how it might look if user is on context:
	// ctx := r.Context()
	// if userInfo, ok := ctx.Value("user_info").(*UserInfo); ok {
	// 	return userInfo, nil
	// }

	// Dummy user for now:
	return &UserInfo{
		ID:   "admin_user_123", // This ID should be the authenticated user's ID
		Type: "user",           // This should be the type of the authenticated user
	}, nil
}

// checkPermission checks if a subject is authorized to perform an action on a resource.
// It uses the configured Permify client.
func (p *PermifyAuthzChecker) checkPermission(ctx context.Context, subject *UserInfo, action string, resourceType string, resourceID string) (bool, error) {
	if p.client == nil {
		return false, fmt.Errorf("Permify client is not initialized")
	}

	// Construct the Permify Subject
	permifySubject := &permify_pb.Subject{
		Type: subject.Type,
		Id:   subject.ID,
	}

	// Construct the Permify Resource
	permifyResource := &permify_pb.Resource{
		Type: resourceType,
		Id:   resourceID,
	}

	// Construct the Permify Action
	permifyAction := &permify_pb.Action{
		Name: action,
	}

	// Build the check request
	checkReq := &permify_client.CheckRequest{
		Subject:    permifySubject,
		Resource:   permifyResource,
		Action:     permifyAction,
		// TenantID:  // Add if your Permify setup uses tenants
		// Metadata:  // Add if needed, e.g., for schema version
	}

	log.Printf("Checking permission for Subject: %s:%s, Action: %s, Resource: %s:%s",
		subject.Type, subject.ID, action, resourceType, resourceID)

	// Perform the check
	res, err := p.client.Check(ctx, checkReq)
	if err != nil {
		// Log the error but return false for access denied, as the system should
		// ideally deny access if checks fail, rather than allowing potentially
		// unauthorized actions. Consider a more nuanced approach for production.
		log.Printf("Error checking permission for %s:%s on %s:%s: %v",
			subject.Type, subject.ID, resourceType, resourceID, err)
		return false, fmt.Errorf("failed to perform authorization check: %w", err)
	}

	return res.Allowed, nil
}

// AuthzMiddleware creates a Gorilla Mux middleware to enforce Permify authorization.
// It requires a PermifyAuthzChecker instance and a handler for the protected route.
func AuthzMiddleware(authzChecker *PermifyAuthzChecker, resourceType, resourceID string, action string) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userInfo, err := GetUserInfoFromRequest(r)
			if err != nil {
				log.Printf("Failed to get user info: %v", err)
				http.Error(w, "Unauthorized: Cannot identify user", http.StatusUnauthorized)
				return
			}

			allowed, err := authzChecker.checkPermission(r.Context(), userInfo, action, resourceType, resourceID)
			if err != nil {
				log.Printf("Authorization check failed: %v", err)
				// Log the error but return a generic error to the client to avoid leaking info.
				http.Error(w, "Internal Server Error: Authorization check failed", http.StatusInternalServerError)
				return
			}

			if !allowed {
				log.Printf("Access denied for user %s:%s to %s:%s/%s", userInfo.Type, userInfo.ID, resourceType, resourceID, action)
				http.Error(w, "Forbidden: You do not have permission to perform this action.", http.StatusForbidden)
				return
			}

			// If authorized, proceed to the next handler
			next.ServeHTTP(w, r)
		})
	}
}

// Helper function to determine Permify resource type and ID from request path/variables.
// This is a common pattern for API middleware.
// This function needs to be adapted based on how routes are structured in server.go.
func getResourceInfoFromRequest(r *http.Request) (resourceType, resourceID string, err error) {
	// Example: Route like /api/v1/roles/{role_id}
	vars := mux.Vars(r)
	if roleID, ok := vars["role_id"]; ok && roleID != "" {
		return ResourceRole, roleID, nil
	}
	// Example: Route like /api/v1/policies/{policy_name}
	if policyName, ok := vars["policy_name"]; ok && policyName != "" {
		return ResourceTypePolicy, policyName, nil
	}
	// Example: Route like /api/v1/groups/{group_id}
	if groupID, ok := vars["group_id"]; ok && groupID != "" {
		return ResourceGroup, groupID, nil
	}

	// If no specific resource ID can be extracted from path, maybe the action applies
	// to a collection or a default resource.
	// For example, ListPolicies might not have a specific resource ID in path.
	// In such cases, the resourceType might be sufficient or a default ID could be used.
	// This needs careful consideration based on the actual API endpoints.

	// For operations that don't have a specific ID in the path, like "list" or "create",
	// we might use an empty resourceID or a default value.
	// Example: For creating a new role, the resourceType is ResourceRole, but there's no specific ID yet.
	// The `checkPermission` function might need to handle this scenario where resourceID is empty.
	// For simplicity, let's assume resourceID is expected for most operations,
	// and return an error if it cannot be determined.
	// A better approach might be to pass resourceType and resourceID directly in the handler setup.

	return "", "", fmt.Errorf("could not determine resource type and ID from request path")
}

// This function is a placeholder and needs to be called in server.go to initialize
// the Permify client and the authorization checker.
// Example usage in server.go's main function:
// permifyClient, err := permify_client.NewClient(...)
// if err != nil { log.Fatal(err) }
// authzChecker := NewPermifyAuthzChecker(permifyClient)
// // Then wrap handlers with AuthzMiddleware
// protectedHandler := AuthzMiddleware(authzChecker, ResourceRole, "{role_id}", ActionRead)(originalHandler)
// r.HandleFunc("/api/v1/roles/{role_id}", protectedHandler)

func init() {
	// This init function is intended for global setup if needed,
	// but typically dependencies like clients are injected where used.
	// Leaving this here as a reminder for potential global setup patterns.
}
