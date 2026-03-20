package unit

import (
	"context"
	"errors"
	"net/http"
	"testing"

	permify_client "github.com/permify/permify-go/pkg/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"taiga-back/pkg/authz"
)

// MockPermifyClient is a mock implementation of the permify_client.Client interface.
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

// Implement other methods of permify_client.Client that might be needed by AuthzChecker
// For this specific feature, only Check is strictly required by AuthzChecker.
// If AuthzChecker were to use other methods, they'd need to be mocked here.

// MockUserInfoExtractor is a mock for GetUserInfoFromRequest.
type MockUserInfoExtractor func(r *http.Request) (*authz.UserInfo, error)

// TestPermifyAuthzChecker_CheckPermission_HappyPath tests a successful authorization check.
func TestPermifyAuthzChecker_CheckPermission_HappyPath(t *testing.T) {
	mockClient := new(MockPermifyClient)
	authzChecker := authz.NewPermifyAuthzChecker(mockClient)

	// Define expected request and response
	subject := &authz.UserInfo{ID: "user-123", Type: "user"}
	action := authz.ActionRead
	resourceType := authz.ResourceTypeRole
	resourceID := "role-456"

	checkRequest := &permify_client.CheckRequest{
		Subject: &permify_client.Subject{Type: subject.Type, Id: subject.Id},
		Resource: &permify_client.Resource{Type: resourceType, Id: resourceID},
		Action: &permify_client.Action{Name: action},
	}
	expectedResponse := &permify_client.CheckResponse{Allowed: true}

	// Configure mock client to return the expected response for the Check call
	mockClient.On("Check", mock.Anything, checkRequest).Return(expectedResponse, nil).Once()

	// Perform the check
	allowed, err := authzChecker.checkPermission(context.Background(), subject, action, resourceType, resourceID)

	// Assertions
	assert.NoError(t, err)
	assert.True(t, allowed)
	mockClient.AssertExpectations(t)
}

// TestPermifyAuthzChecker_CheckPermission_Denied tests a denied authorization check.
func TestPermifyAuthzChecker_CheckPermission_Denied(t *testing.T) {
	mockClient := new(MockPermifyClient)
	authzChecker := authz.NewPermifyAuthzChecker(mockClient)

	subject := &authz.UserInfo{ID: "user-123", Type: "user"}
	action := authz.ActionRead
	resourceType := authz.ResourceTypeRole
	resourceID := "role-456"

	checkRequest := &permify_client.CheckRequest{
		Subject: &permify_client.Subject{Type: subject.Type, Id: subject.Id},
		Resource: &permify_client.Resource{Type: resourceType, Id: resourceID},
		Action: &permify_client.Action{Name: action},
	}
	expectedResponse := &permify_client.CheckResponse{Allowed: false}

	mockClient.On("Check", mock.Anything, checkRequest).Return(expectedResponse, nil).Once()

	allowed, err := authzChecker.checkPermission(context.Background(), subject, action, resourceType, resourceID)

	assert.NoError(t, err)
	assert.False(t, allowed)
	mockClient.AssertExpectations(t)
}

// TestPermifyAuthzChecker_CheckPermission_ClientError tests when the Permify client returns an error.
func TestPermifyAuthzChecker_CheckPermission_ClientError(t *testing.T) {
	mockClient := new(MockPermifyClient)
	authzChecker := authz.NewPermifyAuthzChecker(mockClient)

	subject := &authz.UserInfo{ID: "user-123", Type: "user"}
	action := authz.ActionRead
	resourceType := authz.ResourceTypeRole
	resourceID := "role-456"

	checkRequest := &permify_client.CheckRequest{
		Subject: &permify_client.Subject{Type: subject.Type, Id: subject.Id},
		Resource: &permify_client.Resource{Type: resourceType, Id: resourceID},
		Action: &permify_client.Action{Name: action},
	}
	clientError := errors.New("permify service unavailable")

	mockClient.On("Check", mock.Anything, checkRequest).Return(nil, clientError).Once()

	allowed, err := authzChecker.checkPermission(context.Background(), subject, action, resourceType, resourceID)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to perform authorization check")
	assert.False(t, allowed) // Should be false if an error occurs
	mockClient.AssertExpectations(t)
}

// TestPermifyAuthzChecker_CheckPermission_UninitializedClient tests when the Permify client is nil.
func TestPermifyAuthzChecker_CheckPermission_UninitializedClient(t *testing.T) {
	// Create checker with a nil client
	authzChecker := &authz.PermifyAuthzChecker{client: nil}

	subject := &authz.UserInfo{ID: "user-123", Type: "user"}
	action := authz.ActionRead
	resourceType := authz.ResourceTypeRole
	resourceID := "role-456"

	allowed, err := authzChecker.checkPermission(context.Background(), subject, action, resourceType, resourceID)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Permify client is not initialized")
	assert.False(t, allowed)
}

// TestAuthzMiddleware_Unauthorized tests that the middleware denies access when authorization fails.
func TestAuthzMiddleware_Unauthorized(t *testing.T) {
	mockClient := new(MockPermifyClient)
	authzChecker := authz.NewPermifyAuthzChecker(mockClient)

	// Mock GetUserInfoFromRequest to return a user
	mockUserInfoExtractor := func(r *http.Request) (*authz.UserInfo, error) {
		return &authz.UserInfo{ID: "test-user", Type: "user"}, nil
	}

	// Configure mock client to deny permission
	subject := &authz.UserInfo{ID: "test-user", Type: "user"}
	resourceType := authz.ResourceTypeRole
	resourceID := "role-to-delete"
	action := authz.ActionDelete

	checkRequest := &permify_client.CheckRequest{
		Subject: &permify_client.Subject{Type: subject.Type, Id: subject.Id},
		Resource: &permify_client.Resource{Type: resourceType, Id: resourceID},
		Action: &permify_client.Action{Name: action},
	}
	deniedResponse := &permify_client.CheckResponse{Allowed: false}
	mockClient.On("Check", mock.Anything, checkRequest).Return(deniedResponse, nil).Once()

	// Create a dummy next handler that will never be called
	nextHandlerCalled := false
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextHandlerCalled = true
	})

	// Create the middleware
	middleware := authz.AuthzMiddleware(authzChecker, resourceType, resourceID, action)

	// Create a request
	req, _ := http.NewRequest("DELETE", "/api/v1/roles/role-to-delete", nil)
	// Mock the user info extraction by setting a context value
	req = req.WithContext(context.WithValue(req.Context(), "userInfoExtractor", mockUserInfoExtractor))

	// Use a ResponseRecorder to capture the response
	rr := &http.ResponseRecorder{}

	// Apply the middleware
	middleware(nextHandler).ServeHTTP(rr, req)

	// Assertions
	assert.False(t, nextHandlerCalled, "Next handler should not have been called")
	assert.Equal(t, http.StatusForbidden, rr.Code, "Response code should be 403 Forbidden")
	mockClient.AssertExpectations(t)
}

// TestAuthzMiddleware_Authorized tests that the middleware allows access when authorization succeeds.
func TestAuthzMiddleware_Authorized(t *testing.T) {
	mockClient := new(MockPermifyClient)
	authzChecker := authz.NewPermifyAuthzChecker(mockClient)

	mockUserInfoExtractor := func(r *http.Request) (*authz.UserInfo, error) {
		return &authz.UserInfo{ID: "test-user", Type: "user"}, nil
	}

	// Configure mock client to allow permission
	subject := &authz.UserInfo{ID: "test-user", Type: "user"}
	resourceType := authz.ResourceTypeRole
	resourceID := "role-to-read"
	action := authz.ActionRead

	checkRequest := &permify_client.CheckRequest{
		Subject: &permify_client.Subject{Type: subject.Type, Id: subject.Id},
		Resource: &permify_client.Resource{Type: resourceType, Id: resourceID},
		Action: &permify_client.Action{Name: action},
	}
	allowedResponse := &permify_client.CheckResponse{Allowed: true}
	mockClient.On("Check", mock.Anything, checkRequest).Return(allowedResponse, nil).Once()

	// Create a dummy next handler that *should* be called
	nextHandlerCalled := false
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextHandlerCalled = true
		w.WriteHeader(http.StatusOK) // Simulate a successful handler execution
	})

	// Create the middleware
	middleware := authz.AuthzMiddleware(authzChecker, resourceType, resourceID, action)

	// Create a request
	req, _ := http.NewRequest("GET", "/api/v1/roles/role-to-read", nil)
	req = req.WithContext(context.WithValue(req.Context(), "userInfoExtractor", mockUserInfoExtractor))

	rr := &http.ResponseRecorder{}

	// Apply the middleware
	middleware(nextHandler).ServeHTTP(rr, req)

	// Assertions
	assert.True(t, nextHandlerCalled, "Next handler should have been called")
	assert.Equal(t, http.StatusOK, rr.Code, "Response code should be 200 OK")
	mockClient.AssertExpectations(t)
}

// TestAuthzMiddleware_UserInfoError tests middleware handling when GetUserInfoFromRequest fails.
func TestAuthzMiddleware_UserInfoError(t *testing.T) {
	mockClient := new(MockPermifyClient) // Client won't even be called
	authzChecker := authz.NewPermifyAuthzChecker(mockClient)

	// Mock GetUserInfoFromRequest to return an error
	userInfoError := errors.New("failed to extract user")
	mockUserInfoExtractor := func(r *http.Request) (*authz.UserInfo, error) {
		return nil, userInfoError
	}

	// Dummy values for middleware
	resourceType := authz.ResourceTypeRole
	action := authz.ActionRead

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("Next handler should not be called when user info extraction fails")
	})

	middleware := authz.AuthzMiddleware(authzChecker, resourceType, resourceID, action)

	req, _ := http.NewRequest("GET", "/api/v1/roles/some-role", nil)
	req = req.WithContext(context.WithValue(req.Context(), "userInfoExtractor", mockUserInfoExtractor))

	rr := &http.ResponseRecorder{}

	middleware(nextHandler).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusUnauthorized, rr.Code, "Response code should be 401 Unauthorized")
	assert.Contains(t, rr.Body.String(), "Unauthorized: Cannot identify user")
	mockClient.AssertNotCalled(t, "Check") // Ensure client.Check was not called
}

// TestAuthzMiddleware_ClientError tests middleware handling when Permify client check fails.
func TestAuthzMiddleware_ClientError(t *testing.T) {
	mockClient := new(MockPermifyClient)
	authzChecker := authz.NewPermifyAuthzChecker(mockClient)

	mockUserInfoExtractor := func(r *http.Request) (*authz.UserInfo, error) {
		return &authz.UserInfo{ID: "test-user", Type: "user"}, nil
	}

	// Configure mock client to return an error
	subject := &authz.UserInfo{ID: "test-user", Type: "user"}
	resourceType := authz.ResourceTypeRole
	resourceID := "role-to-read"
	action := authz.ActionRead

	checkRequest := &permify_client.CheckRequest{
		Subject: &permify_client.Subject{Type: subject.Type, Id: subject.Id},
		Resource: &permify_client.Resource{Type: resourceType, Id: resourceID},
		Action: &permify_client.Action{Name: action},
	}
	clientError := errors.New("permify connection error")
	mockClient.On("Check", mock.Anything, checkRequest).Return(nil, clientError).Once()

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("Next handler should not be called when Permify client returns an error")
	})

	middleware := authz.AuthzMiddleware(authzChecker, resourceType, resourceID, action)

	req, _ := http.NewRequest("GET", "/api/v1/roles/role-to-read", nil)
	req = req.WithContext(context.WithValue(req.Context(), "userInfoExtractor", mockUserInfoExtractor))

	rr := &http.ResponseRecorder{}

	middleware(nextHandler).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code, "Response code should be 500 Internal Server Error")
	assert.Contains(t, rr.Body.String(), "Internal Server Error: Authorization check failed")
	mockClient.AssertExpectations(t)
}

// Helper function to create a mock request for testing middleware.
func createMockRequest(method, url, bodyString string, userInfo *authz.UserInfo) *http.Request {
	req, _ := http.NewRequest(method, url, nil) // nil body for simplicity here, adjust if body needed
	if bodyString != "" {
		req, _ = http.NewRequest(method, url, strings.NewReader(bodyString))
	}

	// Inject mock user info into context
	ctx := req.Context()
	ctx = context.WithValue(ctx, "userInfoExtractor", func(r *http.Request) (*authz.UserInfo, error) {
		return userInfo, nil
	})
	req = req.WithContext(ctx)

	return req
}
