import requests
import json
import pytest
import time

# --- IMPORTANT: GO SERVER DEPENDENCY ---
# These integration tests require the Go 'permify-server' to be running on localhost:8080.
# The 'go' command was not found in the environment, preventing automated build and startup
# of the Go server from within these tests.
# Please ensure the Go server is manually started before running these tests.
# Example: navigate to the project root, then run `go build -o permify-server ./cmd/permify && ./permify-server`

BASE_URL = "http://localhost:8080/api/v1/policies/simulate"

# A small delay to allow the server to start up if it were being managed
# For manual execution, this delay is less critical but good practice.
# @pytest.fixture(scope="session", autouse=True)
# def go_server():
#     """
#     Fixture to start and stop the Go server.
#     Requires 'go' command to be available.
#     """
#     # This part would typically build and run the Go server in a subprocess.
#     # Due to 'go: command not found', this is commented out.
#     # Example (conceptual):
#     # server_process = subprocess.Popen(["./permify-server"], cwd="/path/to/project_root")
#     # time.sleep(2) # Give server time to start
#     # yield
#     # server_process.terminate()
#     print("
WARNING: Go server not managed by test fixture. Please start manually on :8080.")
#     yield
#     print("
NOTICE: Assuming Go server was manually stopped.")


def test_happy_path_admin_read_allowed():
    """
    Test case for an admin user performing a read action, which should be allowed.
    Corresponds to Rule 1 in simulator.go.
    """
    payload = {
        "user": {"id": "admin-user-1", "name": "Admin Joe", "roles": ["admin", "member"]},
        "resource": {"id": "document-123", "type": "document"},
        "action": "read",
        "context": {}
    }
    response = requests.post(BASE_URL, json=payload)
    assert response.status_code == 200
    data = response.json()
    assert data["decision"] is True
    assert any("allow-admin-read" in s["rule_name"] for s in data["policy_snippets"])


def test_happy_path_unprivileged_write_confidential_denied():
    """
    Test case for an unprivileged user attempting to write to a confidential resource,
    which should be denied. Corresponds to Rule 2 in simulator.go.
    """
    payload = {
        "user": {"id": "user-456", "name": "Regular Jane", "roles": ["member"]},
        "resource": {"id": "secret-report-42", "type": "confidential"},
        "action": "write",
        "context": {}
    }
    response = requests.post(BASE_URL, json=payload)
    assert response.status_code == 200
    data = response.json()
    assert data["decision"] is False
    assert any("deny-confidential-write-unprivileged" in s["rule_name"] for s in data["policy_snippets"])


def test_edge_case_privileged_write_confidential_allowed():
    """
    Test case for a privileged user attempting to write to a confidential resource,
    which should be allowed. Corresponds to Rule 2 in simulator.go.
    """
    payload = {
        "user": {"id": "privileged-user-789", "name": "Privileged Pat", "roles": ["member", "privileged"]},
        "resource": {"id": "secret-report-43", "type": "confidential"},
        "action": "write",
        "context": {}
    }
    response = requests.post(BASE_URL, json=payload)
    assert response.status_code == 200
    data = response.json()
    assert data["decision"] is True
    assert any("allow-confidential-write-privileged" in s["rule_name"] for s in data["policy_snippets"])


def test_edge_case_public_resource_read_allowed():
    """
    Test case for any user reading a public resource, which should be allowed.
    Corresponds to Rule 3 in simulator.go.
    """
    payload = {
        "user": {"id": "guest-user", "name": "Guest", "roles": ["guest"]},
        "resource": {"id": "public-doc-1", "type": "public"},
        "action": "read",
        "context": {}
    }
    response = requests.post(BASE_URL, json=payload)
    assert response.status_code == 200
    data = response.json()
    assert data["decision"] is True
    assert any("allow-public-read" in s["rule_name"] for s in data["policy_snippets"])


def test_error_handling_simulated_error_user():
    """
    Test case for the special 'error_user' that simulates a backend error.
    """
    payload = {
        "user": {"id": "error_user", "name": "Error Test", "roles": []},
        "resource": {"id": "any-resource", "type": "any"},
        "action": "read",
        "context": {}
    }
    response = requests.post(BASE_URL, json=payload)
    assert response.status_code == 200 # The API returns 200 even with simulated error, error is in body
    data = response.json()
    assert data["decision"] is False
    assert "Simulated error for 'error_user'" in data["error"]


def test_error_handling_invalid_json_input():
    """
    Test sending malformed JSON input to the endpoint.
    """
    # Send invalid JSON
    invalid_json_payload = "this is not valid json"
    response = requests.post(BASE_URL, data=invalid_json_payload, headers={'Content-Type': 'application/json'})
    assert response.status_code == 400 # Bad Request
    assert "Invalid request body" in response.text
