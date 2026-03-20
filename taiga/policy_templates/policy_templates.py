# policy_templates.py

# Predefined policy templates for common use cases.

RBAC_TEMPLATES = [
    {
        "name": "Basic RBAC",
        "description": "A simple Role-Based Access Control setup.",
        "template": {
            "roles": [
                {"id": "admin", "name": "Administrator", "description": "Full access"},
                {"id": "member", "name": "Member", "description": "Standard user access"},
            ],
            "permissions": [
                {"role_id": "admin", "action_id": "*", "resource_id": "*"}, # Admin has all permissions
                {"role_id": "member", "action_id": "read", "resource_id": "resource:*"}, # Member can read any resource
                {"role_id": "member", "action_id": "create", "resource_id": "resource:own"}, # Member can create their own resources
            ],
            "resources": [
                {"id": "resource:own", "name": "Own Resources"},
                {"id": "resource:all", "name": "All Resources"},
            ],
            "actions": [
                {"id": "read", "name": "Read"},
                {"id": "create", "name": "Create"},
                {"id": "update", "name": "Update"},
                {"id": "delete", "name": "Delete"},
            ],
        }
    },
    {
        "name": "Project Team RBAC",
        "description": "RBAC for project members with roles like Owner, Developer, Tester.",
        "template": {
            "roles": [
                {"id": "owner", "name": "Project Owner", "description": "Manages project settings and members"},
                {"id": "developer", "name": "Developer", "description": "Can create, update, and manage tasks/stories"},
                {"id": "tester", "name": "Tester", "description": "Can create and update bugs"},
                {"id": "viewer", "name": "Viewer", "description": "Read-only access"},
            ],
            "permissions": [
                {"role_id": "owner", "action_id": "*", "resource_id": "*"},
                {"role_id": "developer", "action_id": "create", "resource_id": "task:*"},
                {"role_id": "developer", "action_id": "update", "resource_id": "task:*"},
                {"role_id": "developer", "action_id": "create", "resource_id": "userstory:*"},
                {"role_id": "developer", "action_id": "update", "resource_id": "userstory:*"},
                {"role_id": "tester", "action_id": "create", "resource_id": "bug:*"},
                {"role_id": "tester", "action_id": "update", "resource_id": "bug:*"},
                {"role_id": "viewer", "action_id": "read", "resource_id": "*"},
            ],
            "resources": [
                {"id": "task:*", "name": "Tasks"},
                {"id": "userstory:*", "name": "User Stories"},
                {"id": "bug:*", "name": "Bugs"},
                {"id": "*", "name": "All Project Data"},
            ],
            "actions": [
                {"id": "read", "name": "Read"},
                {"id": "create", "name": "Create"},
                {"id": "update", "name": "Update"},
                {"id": "delete", "name": "Delete"},
                {"id": "manage_members", "name": "Manage Members"},
            ],
        }
    },
]

ABAC_TEMPLATES = [
    {
        "name": "Attribute-Based Access Control (Simple)",
        "description": "Access based on user attributes and resource attributes.",
        "template": {
            "policies": [
                {
                    "id": "allow_own_resource_creation",
                    "description": "Allow users to create resources if their department matches the resource's department.",
                    "effect": "allow",
                    "conditions": [
                        {"attribute": "user.department", "operator": "equals", "value": "resource.department"}
                    ],
                    "actions": ["create"],
                    "resources": ["resource:*"]
                },
                {
                    "id": "deny_read_sensitive_data",
                    "description": "Deny access to sensitive resources for users not in the 'security' group.",
                    "effect": "deny",
                    "conditions": [
                        {"attribute": "resource.sensitivity", "operator": "equals", "value": "high"},
                        {"attribute": "user.group", "operator": "not_equals", "value": "security"}
                    ],
                    "actions": ["read"],
                    "resources": ["resource:sensitive:*"]
                }
            ],
            "attributes": {
                "user": [
                    {"id": "user.department", "name": "Department", "type": "string"},
                    {"id": "user.group", "name": "Group", "type": "string"}
                ],
                "resource": [
                    {"id": "resource.department", "name": "Department", "type": "string"},
                    {"id": "resource.sensitivity", "name": "Sensitivity", "type": "string"}
                ]
            },
            "operators": ["equals", "not_equals", "greater_than", "less_than"],
            "actions": [
                {"id": "read", "name": "Read"},
                {"id": "create", "name": "Create"},
                {"id": "update", "name": "Update"},
                {"id": "delete", "name": "Delete"},
            ],
            "resources": [
                 {"id": "resource:*", "name": "Generic Resources"},
                 {"id": "resource:sensitive:*", "name": "Sensitive Resources"},
            ]
        }
    }
]
