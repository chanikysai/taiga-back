package sdk

import (
	"encoding/json"
	"fmt"
	"bytes"
	"net/http"
)

// Subject represents a subject in the policy.
type Subject struct {
	Type     string `json:"type"`
	ID       string `json:"id"`
	Relation string `json:"relation,omitempty"`
}

// Resource represents a resource in the policy.
type Resource struct {
	Type string `json:"type"`
	ID   string `json:"id,omitempty"`
}

// Action represents an action in the policy.
type Action struct {
	Name string `json:"name"`
}

// Condition represents a condition in the policy.
type Condition struct {
	Rule    string                 `json:"rule"`
	Context map[string]interface{} `json:"context,omitempty"`
}

// Policy represents the complete policy structure.
type Policy struct {
	Subjects  []Subject   `json:"subjects,omitempty"`
	Resources []Resource  `json:"resources,omitempty"`
	Actions   []Action    `json:"actions,omitempty"`
	Conditions []Condition `json:"conditions,omitempty"`
}

// PolicyBuilder helps construct a Policy object.
type PolicyBuilder struct {
	policy Policy
}

// NewPolicyBuilder creates a new PolicyBuilder.
func NewPolicyBuilder() *PolicyBuilder {
	return &PolicyBuilder{}
}

// WithSubject adds a subject to the policy.
func (pb *PolicyBuilder) WithSubject(subType, id string, relation ...string) *PolicyBuilder {
	s := Subject{Type: subType, ID: id}
	if len(relation) > 0 {
		s.Relation = relation[0]
	}
	pb.policy.Subjects = append(pb.policy.Subjects, s)
	return pb
}

// WithResource adds a resource to the policy.
func (pb *PolicyBuilder) WithResource(resType string, id ...string) *PolicyBuilder {
	r := Resource{Type: resType}
	if len(id) > 0 {
		r.ID = id[0]
	}
	pb.policy.Resources = append(pb.policy.Resources, r)
	return pb
}

// WithAction adds an action to the policy.
func (pb *PolicyBuilder) WithAction(name string) *PolicyBuilder {
	pb.policy.Actions = append(pb.policy.Actions, Action{Name: name})
	return pb
}

// WithCondition adds a condition to the policy.
func (pb *PolicyBuilder) WithCondition(rule string, context map[string]interface{}) *PolicyBuilder {
	c := Condition{Rule: rule, Context: context}
	if context == nil {
		c.Context = make(map[string]interface{})
	}
	pb.policy.Conditions = append(pb.policy.Conditions, c)
	return pb
}

// Build finalizes the policy construction.
func (pb *PolicyBuilder) Build() Policy {
	return pb.policy
}

// BuildJSON finalizes the policy construction and returns it as a JSON string.
func (pb *PolicyBuilder) BuildJSON() (string, error) {
	jsonBytes, err := json.MarshalIndent(pb.policy, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal policy to JSON: %w", err)
	}
	return string(jsonBytes), nil
}

// SendPolicyToPermify is a placeholder function to simulate sending a policy to the Permify API.
func SendPolicyToPermify(policyJSON string, apiURL string, apiKey string) (string, error) {
	if apiURL == "" {
		apiURL = "http://localhost:8080/v1/policies"
	}
	
	fmt.Printf("Sending policy to Permify API at %s:
%s
", apiURL, policyJSON)

	// In a real scenario, this would involve an HTTP POST request.
	req, err := http.NewRequest("POST", apiURL, bytes.NewBufferString(policyJSON))
	if err != nil {
		return "", fmt.Errorf("failed to create HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("error sending policy to Permify API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Permify API returned status %d: %s", resp.StatusCode, resp.Status)
	}

	bodyBytes := new(bytes.Buffer)
    _, err = bodyBytes.ReadFrom(resp.Body)
    if err != nil {
        return "", fmt.Errorf("failed to read response body: %w", err)
    }

	return fmt.Sprintf("Policy successfully sent. Response: %s", bodyBytes.String()), nil
}

