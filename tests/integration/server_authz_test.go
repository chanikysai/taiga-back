package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"taiga-back/cmd/permify" // Import the main package of the server
	"taiga-back/pkg/api/v1"
	"taiga-back/pkg/authz"
	permify_client "github.com/permify/permify-go/pkg/client" // Permify client for mocking
)

// MockPermifyClient for integration tests, similar to the unit test one.
type MockPermifyClient struct {
	mock.Mock
}

func (m *MockPermifyClient) Check(ctx context.Context, req *permify_client.CheckRequest, opts ...permify_client.CallOption) (*permify_client.CheckResponse, error) {
	args := m.Called(ctx, req)
	// Check if the first return value is a CheckResponse pointer
	if resp, ok := args.Get(0).(*permify_client.CheckResponse); ok {
		return resp, args.Error(1)
	}
	// If not, it might be nil or an unexpected type, return nil and error
	return nil, args.Error(1)
}

// Ensure MockPermifyClient implements the permify_client.Client interface.
var _ permify_client.Client = (*MockPermifyClient)(nil)

// MockUserInfoExtractor for testing AuthzMiddleware.
// This function needs to be in a scope where it can be set globally for the test or passed via context.
// In permify_auth.go, GetUserInfoFromRequest is a package-level function.
// For testing purposes, we need a way to mock its behavior.
// This requires a slight adjustment to how permify_auth.GetUserInfoFromRequest is implemented or used
// in the AuthzMiddleware. Currently, AuthzMiddleware takes `authz.GetUserInfoFromRequest` directly.
// To mock this, we need to pass a mockable function to the middleware.
// Given the current structure, the most straightforward way is to temporarily replace the package-level
// `authz.GetUserInfoFromRequest` in the test setup. This is generally discouraged but simpler for now.

// Helper to wrap the router and setup mocks for integration tests.
func setupTestServer(t *testing.T, mockClient *MockPermifyClient, mockUserInfo *authz.UserInfo, userInfoErr error) *httptest.Server {
	// Temporarily override the global GetUserInfoFromRequest for this test run.
	originalGetUserInfoFromRequest := authz.GetUserInfoFromRequest
	authz.GetUserInfoFromRequest = func(r *http.Request) (*authz.UserInfo, error) {
		return mockUserInfo, userInfoErr
	}

	// This is a bit tricky: permify.authzChecker is a package-level variable.
	// We need to inject our mock client into it.
	// It's better to refactor `cmd/permify/init` or `main` to accept dependencies.
	// For now, we will override the global variable.
	// This makes tests less isolated and more fragile.
	originalAuthzChecker := permify.AuthzChecker // Assuming it's exposed or can be accessed
	permify.AuthzChecker = authz.NewPermifyAuthzChecker(mockClient)

	// Create and setup the router
	router := permify.SetupRouter()
	testServer := httptest.NewServer(router)

	t.Cleanup(func() {
		testServer.Close()
		// Restore original functions/variables after test
		authz.GetUserInfoFromRequest = originalGetUserInfoFromRequest
		permify.AuthzChecker = originalAuthzChecker
	})
	return testServer
}

// TestAuthzMiddlewareIntegration_Authorized tests authorized access to a protected route.
func TestAuthzMiddlewareIntegration_Authorized(t *testing.T) {
	mockClient := new(MockPermifyClient)
	mockUser := &authz.UserInfo{ID: "authorized-user", Type: "user"}

	// Mock the Permify client to allow the action
	expectedCheckReq := &permify_client.CheckRequest{
		Subject:  &permify_client.Subject{Type: mockUser.Type, Id: mockUser.ID},
		Resource: &permify_client.Resource{Type: authz.ResourceTypeRole, Id: ""}, // No specific ID for LIST
		Action:   &permify_client.Action{Name: authz.ActionList},
	}
	mockClient.On("Check", mock.Anything, expectedCheckReq).Return(&permify_client.CheckResponse{Allowed: true}, nil).Once()

	server := setupTestServer(t, mockClient, mockUser, nil)

	req, _ := http.NewRequest("GET", server.URL+"/api/v1/roles", nil)
	resp, err := http.DefaultClient.Do(req)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockClient.AssertExpectations(t)
	// Verify some content if possible, e.g., that it's a JSON response
	var listRolesResponse permify_pb.ListRolesResponse
	err = json.NewDecoder(resp.Body).Decode(&listRolesResponse)
	assert.NoError(t, err)
	assert.NotEmpty(t, listRolesResponse.Roles)
}

// TestAuthzMiddlewareIntegration_Forbidden tests denied access to a protected route.
func TestAuthzMiddlewareIntegration_Forbidden(t *testing.T) {
	mockClient := new(MockPermifyClient)
	mockUser := &authz.UserInfo{ID: "unauthorized-user", Type: "user"}

	// Mock the Permify client to deny the action
	expectedCheckReq := &permify_client.CheckRequest{
		Subject:  &permify_client.Subject{Type: mockUser.Type, Id: mockUser.ID},
		Resource: &permify_client.Resource{Type: authz.ResourceTypeRole, Id: ""},
		Action:   &permify_client.Action{Name: authz.ActionList},
	}
	mockClient.On("Check", mock.Anything, expectedCheckReq).Return(&permify_client.CheckResponse{Allowed: false}, nil).Once()

	server := setupTestServer(t, mockClient, mockUser, nil)

	req, _ := http.NewRequest("GET", server.URL+"/api/v1/roles", nil)
	resp, err := http.DefaultClient.Do(req)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	bodyBytes, _ := io.ReadAll(resp.Body)
	assert.Contains(t, string(bodyBytes), "Forbidden: You do not have permission to perform this action.")
	mockClient.AssertExpectations(t)
}

// TestAuthzMiddlewareIntegration_Unauthorized_UserInfoError tests when user info extraction fails.
func TestAuthzMiddlewareIntegration_Unauthorized_UserInfoError(t *testing.T) {
	mockClient := new(MockPermifyClient) // Client should not be called
	mockUser := &authz.UserInfo{}
	userInfoError := errors.New("failed to parse auth token")

	server := setupTestServer(t, mockClient, mockUser, userInfoError)

	req, _ := http.NewRequest("GET", server.URL+"/api/v1/roles", nil)
	resp, err := http.DefaultClient.Do(req)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	bodyBytes, _ := io.ReadAll(resp.Body)
	assert.Contains(t, string(bodyBytes), "Unauthorized: Cannot identify user")
	mockClient.AssertNotCalled(t, "Check") // Verify Permify client was not called
}

// TestAuthzMiddlewareIntegration_InternalServerError_PermifyClientError tests when Permify client returns an error.
func TestAuthzMiddlewareIntegration_InternalServerError_PermifyClientError(t *testing.T) {
	mockClient := new(MockPermifyClient)
	mockUser := &authz.UserInfo{ID: "some-user", Type: "user"}

	// Mock the Permify client to return an error
	expectedCheckReq := &permify_client.CheckRequest{
		Subject:  &permify_client.Subject{Type: mockUser.Type, Id: mockUser.ID},
		Resource: &permify_client.Resource{Type: authz.ResourceTypeRole, Id: ""},
		Action:   &permify_client.Action{Name: authz.ActionList},
	}
	permifyError := errors.New("permify service connection failed")
	mockClient.On("Check", mock.Anything, expectedCheckReq).Return(nil, permifyError).Once()

	server := setupTestServer(t, mockClient, mockUser, nil)

	req, _ := http.NewRequest("GET", server.URL+"/api/v1/roles", nil)
	resp, err := http.DefaultClient.Do(req)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	bodyBytes, _ := io.ReadAll(resp.Body)
	assert.Contains(t, string(bodyBytes), "Internal Server Error: Authorization check failed")
	mockClient.AssertExpectations(t)
}

// TestUnprotectedRoute_StillWorks tests that routes not protected by middleware still function.
func TestUnprotectedRoute_StillWorks(t *testing.T) {
	// No authz checks for this route, so no need to mock Permify client or user info
	mockClient := new(MockPermifyClient)
	server := setupTestServer(t, mockClient, nil, nil) // Pass nil for user and error, they won't be used

	// Example: Policy simulation is an unprotected route
	simulationInput := `{"entity_type": "project", "entity_id": "1", "action": "view", "subject_type": "user", "subject_id": "user1"}`
	req, _ := http.NewRequest("POST", server.URL+"/api/v1/policies/simulate", strings.NewReader(simulationInput))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var result permify_pb.SimulationResult // Assuming this is the response type for simulation
	err = json.NewDecoder(resp.Body).Decode(&result)
	assert.NoError(t, err)
	assert.Equal(t, "granted", result.Decision) // Assuming mock/default simulation grants access
	mockClient.AssertNotCalled(t, "Check")      // Ensure Permify client was not called
}

// TestProtectedRoute_SpecificResourceID tests a protected route with a specific resource ID.
func TestProtectedRoute_SpecificResourceID(t *testing.T) {
	mockClient := new(MockPermifyClient)
	mockUser := &authz.UserInfo{ID: "admin-user", Type: "user"}
	roleID := "test-role-123"

	// Mock the Permify client to allow the action
	expectedCheckReq := &permify_client.CheckRequest{
		Subject:  &permify_client.Subject{Type: mockUser.Type, Id: mockUser.ID},
		Resource: &permify_client.Resource{Type: authz.ResourceTypeRole, Id: roleID},
		Action:   &permify_client.Action{Name: authz.ActionRead},
	}
	mockClient.On("Check", mock.Anything, expectedCheckReq).Return(&permify_client.CheckResponse{Allowed: true}, nil).Once()

	server := setupTestServer(t, mockClient, mockUser, nil)

	req, _ := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/roles/%s", server.URL, roleID), nil)
	resp, err := http.DefaultClient.Do(req)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockClient.AssertExpectations(t)
	// Additional assertion for specific role content can be added if the mock handler returns it.
}
