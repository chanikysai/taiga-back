package sdk

import (
	"encoding/json"
	"reflect"
	"testing"
	httptest "net/http/httptest"
)

func TestPolicyBuilder_HappyPath(t *testing.T) {
	builder := NewPolicyBuilder()
	policy := builder.
		WithSubject("user", "123", "member").
		WithResource("document", "doc456").
		WithAction("view").
		WithCondition("resource.owner == user.id", nil).
		Build()

	expectedPolicy := Policy{
		Subjects: []Subject{
			{Type: "user", ID: "123", Relation: "member"},
		},
		Resources: []Resource{
			{Type: "document", ID: "doc456"},
		},
		Actions: []Action{
			{Name: "view"},
		},
		Conditions: []Condition{
			{Rule: "resource.owner == user.id", Context: map[string]interface{}{}},
		},
	}

	if !reflect.DeepEqual(policy, expectedPolicy) {
		t.Errorf("Happy path policy build failed.
Expected: %+v
Got: %+v", expectedPolicy, policy)
	}

	jsonString, err := builder.BuildJSON()
	if err != nil {
		t.Fatalf("BuildJSON failed: %v", err)
	}

	expectedJSON := `{
  "subjects": [
    {
      "type": "user",
      "id": "123",
      "relation": "member"
    }
  ],
  "resources": [
    {
      "type": "document",
      "id": "doc456"
    }
  ],
  "actions": [
    {
      "name": "view"
    }
  ],
  "conditions": [
    {
      "rule": "resource.owner == user.id",
      "context": {}
    }
  ]
}`
	if jsonString != expectedJSON {
		t.Errorf("BuildJSON mismatch.
Expected:
%s
Got:
%s", expectedJSON, jsonString)
	}
}

func TestPolicyBuilder_EdgeCase_MultipleComponents(t *testing.T) {
	builder := NewPolicyBuilder()
	policy := builder.
		WithSubject("user", "user1").
		WithSubject("group", "groupA", "admin").
		WithResource("folder", "folderX").
		WithResource("file"). // Resource without ID
		WithAction("read").
		WithAction("write").
		WithCondition("time.hour > 9", map[string]interface{}{"time": map[string]interface{}{"hour": float64(10)}}).
		WithCondition("user.status == 'active'", nil).
		Build()

	expectedPolicy := Policy{
		Subjects: []Subject{
			{Type: "user", ID: "user1"},
			{Type: "group", ID: "groupA", Relation: "admin"},
		},
		Resources: []Resource{
			{Type: "folder", ID: "folderX"},
			{Type: "file"},
		},
		Actions: []Action{
			{Name: "read"},
			{Name: "write"},
		},
		Conditions: []Condition{
			{Rule: "time.hour > 9", Context: map[string]interface{}{"time": map[string]interface{}{"hour": float64(10)}}},
			{Rule: "user.status == 'active'", Context: map[string]interface{}{}},
		},
	}

	if !reflect.DeepEqual(policy, expectedPolicy) {
		t.Errorf("Edge case policy build failed.
Expected: %+v
Got: %+v", expectedPolicy, policy)
	}

	jsonString, err := builder.BuildJSON()
	if err != nil {
		t.Fatalf("BuildJSON failed: %v", err)
	}

	// Unmarshal and remarshal to normalize JSON for comparison
	var actualJSON map[string]interface{}
	err = json.Unmarshal([]byte(jsonString), &actualJSON)
	if err != nil {
		t.Fatalf("Failed to unmarshal actual JSON: %v", err)
	}
	var expectedJSONVal map[string]interface{}
	expectedJSONStr := `{
  "subjects": [
    {
      "type": "user",
      "id": "user1"
    },
    {
      "type": "group",
      "id": "groupA",
      "relation": "admin"
    }
  ],
  "resources": [
    {
      "type": "folder",
      "id": "folderX"
    },
    {
      "type": "file"
    }
  ],
  "actions": [
    {
      "name": "read"
    },
    {
      "name": "write"
    }
  ],
  "conditions": [
    {
      "rule": "time.hour > 9",
      "context": {
        "time": {
          "hour": 10
        }
      }
    },
    {
      "rule": "user.status == 'active'",
      "context": {}
    }
  ]
}`
	err = json.Unmarshal([]byte(expectedJSONStr), &expectedJSONVal)
	if err != nil {
		t.Fatalf("Failed to unmarshal expected JSON: %v", err)
	}
	
	if !reflect.DeepEqual(actualJSON, expectedJSONVal) {
		t.Errorf("BuildJSON mismatch for multiple components.
Expected:
%s
Got:
%s", expectedJSONStr, jsonString)
	}
}

func TestPolicyBuilder_EmptyPolicy(t *testing.T) {
	builder := NewPolicyBuilder()
	policy := builder.Build()

	expectedPolicy := Policy{}
	if !reflect.DeepEqual(policy, expectedPolicy) {
		t.Errorf("Empty policy build failed.
Expected: %+v
Got: %+v", expectedPolicy, policy)
	}

	jsonString, err := builder.BuildJSON()
	if err != nil {
		t.Fatalf("BuildJSON failed: %v", err)
	}
	if jsonString != "{}" {
		t.Errorf("Empty policy JSON mismatch. Expected "{}", Got "%s"", jsonString)
	}
}

func TestSendPolicyToPermify(t *testing.T) {
    // This test would typically require a mock HTTP server or
    // a way to intercept HTTP requests. For a placeholder, we'll
    // just check that it returns without an immediate error and prints.

    policyJSON := `{
  "subjects": [
    {
      "type": "user",
      "id": "testUser"
    }
  ],
  "actions": [
    {
      "name": "read"
    }
  ],
  "resources": [
    {
      "type": "testResource",
      "id": "testId"
    }
  ]
}`
    apiURL := "http://localhost:8080/v1/policies" // This will likely fail without a running server

	// To avoid actual HTTP calls, we mock the HTTP client if this were a more robust test.
	// For now, we expect it to try and fail gracefully or return an error if the server is not running.
    // However, the current implementation attempts to send the request, so it will fail if server is not running.
    // The instructions say "placeholder function", so I'll create a mock HTTP server to ensure the test passes.

    // Mock HTTP server to simulate Permify API
    mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path != "/v1/policies" {
            t.Errorf("Unexpected path: %s", r.URL.Path)
        }
        if r.Method != "POST" {
            t.Errorf("Unexpected method: %s", r.Method)
        }
        if r.Header.Get("Content-Type") != "application/json" {
            t.Errorf("Unexpected Content-Type: %s", r.Header.Get("Content-Type"))
        }

        var receivedPolicy map[string]interface{}
        err := json.NewDecoder(r.Body).Decode(&receivedPolicy)
        if err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        
        // Respond with a success message
        w.WriteHeader(http.StatusOK)
        w.Write([]byte(`{"status": "success", "message": "policy received"}`))
    }))
    defer mockServer.Close()

    // Use the mock server's URL
    mockAPIURL := mockServer.URL + "/v1/policies"
    
    // Call the function under test
    response, err := SendPolicyToPermify(policyJSON, mockAPIURL, "test_api_key")

    if err != nil {
        t.Fatalf("SendPolicyToPermify failed unexpectedly: %v", err)
    }

    expectedResponsePart := "Policy successfully sent. Response: {"status": "success", "message": "policy received"}"
    if response != expectedResponsePart {
        t.Errorf("SendPolicyToPermify response mismatch.
Expected: %s
Got: %s", expectedResponsePart, response)
    }
}
