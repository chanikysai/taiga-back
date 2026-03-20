
package templates

// PolicyTemplate represents a predefined policy structure.
type PolicyTemplate struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Policy      string `json:"policy"` // Using string for simplicity, could be a more structured type
}

// GetTemplates returns a list of predefined policy templates.
func GetTemplates() []PolicyTemplate {
	return []PolicyTemplate{
		{
			Name:        "RBAC Basic",
			Description: "Role-Based Access Control for basic user roles.",
			// Placeholder for actual policy definition. In a real scenario, this would be a structured policy object or DSL.
			Policy: `{"version": "1.0", "statements": [{"effect": "allow", "actions": ["*"], "resources": ["*"], "principals": ["user:admin"]}]}`,
		},
		{
			Name:        "ABAC Attribute Based",
			Description: "Attribute-Based Access Control based on user and resource attributes.",
			Policy: `{"version": "1.0", "statements": [{"effect": "allow", "actions": ["read"], "resources": ["resource:document"], "conditions": {"user.department": "equals", "resource.owner_department": "user.department"}}]}` ,
		},
		{
			Name:        "Resource Ownership",
			Description: "Allows users to access resources they own.",
			Policy: `{"version": "1.0", "statements": [{"effect": "allow", "actions": ["*"], "resources": ["resource:*"], "conditions": {"user.id": "equals", "resource.owner_id": "user.id"}}]}` ,
		},
	}
}
