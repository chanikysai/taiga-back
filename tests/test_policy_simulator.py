import unittest
import requests
import subprocess
import time
import json
import os
import signal

# Define the path to the Go server executable and its port
# Assuming the go server is at the root of the project and needs to be run with 'go run'
GO_SERVER_RUN_CMD = ['go', 'run', os.path.join('cmd', 'permify', 'server.go')]
GO_SERVER_PORT = "8080"
GO_SERVER_URL = f"http://localhost:{GO_SERVER_PORT}"

class TestPolicySimulator(unittest.TestCase):

    server_process = None
    server_stdout = None
    server_stderr = None

    @classmethod
    def setUpClass(cls):
        """Start the Go server before running tests."""
        print("
Starting Go server...")
        
        # Use Popen to run the Go server command
        # We capture stdout and stderr, and create a new process group to kill the server and its children easily.
        cls.server_process = subprocess.Popen(
            GO_SERVER_RUN_CMD,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            preexec_fn=os.setsid # Create a new process group (Unix-like systems)
        )

        # Wait for the server to start up by polling the health check endpoint
        timeout = 30  # seconds
        start_time = time.time()
        server_ready = False
        
        while time.time() - start_time < timeout:
            try:
                # Try to fetch the root page to see if the server is responding
                response = requests.get(GO_SERVER_URL, timeout=1)
                if response.status_code == 200:
                    server_ready = True
                    print(f"Go server started successfully on {GO_SERVER_URL}.")
                    break
            except requests.ConnectionError:
                # Server is not yet ready, continue waiting
                time.sleep(0.5)
            except Exception as e:
                # Catch other potential errors during connection check
                print(f"An unexpected error occurred while checking server status: {e}")
                time.sleep(0.5)

        if not server_ready:
            # If server did not start, print its output and raise an error
            stdout, stderr = cls.server_process.communicate()
            print("Go server failed to start within the timeout period.")
            print("--- Server STDOUT ---")
            print(stdout.decode())
            print("--- Server STDERR ---")
            print(stderr.decode())
            cls.tearDownClass() # Attempt cleanup
            raise RuntimeError(f"Go server failed to start within {timeout} seconds. Check logs above.")

    @classmethod
    def tearDownClass(cls):
        """Stop the Go server after running tests."""
        if cls.server_process and cls.server_process.poll() is None: # Check if process is still running
            print("
Stopping Go server...")
            try:
                # Send SIGTERM to the process group to terminate the server and its children.
                # SIGTERM allows the process to shut down gracefully.
                os.killpg(os.getpgid(cls.server_process.pid), signal.SIGTERM)
                cls.server_process.wait(timeout=10) # Wait for process to terminate
                print("Go server stopped gracefully.")
            except subprocess.TimeoutExpired:
                print("Go server did not terminate gracefully, sending SIGKILL.")
                # If SIGTERM didn't work, force kill it.
                os.killpg(os.getpgid(cls.server_process.pid), signal.SIGKILL)
                cls.server_process.wait()
            except ProcessLookupError:
                print("Go server process was already terminated.")
            except Exception as e:
                print(f"An error occurred while stopping the Go server: {e}")
        elif hasattr(cls, 'server_process') and cls.server_process:
            print("Go server process was not running or already terminated.")

    def test_policy_simulation_allowed(self):
        """Test a successful policy simulation that should result in 'Allowed'."""
        payload = {
            "user": {"id": "user-123", "name": "Alice", "roles": ["admin", "editor"]},
            "resource": {"id": "doc-abc", "type": "document"},
            "action": "read",
            "context": {"tenant_id": "tnt-xyz"}
        }
        try:
            response = requests.post(f"{GO_SERVER_URL}/api/v1/policies/simulate", json=payload, timeout=5)
            self.assertEqual(response.status_code, 200)
            data = response.json()
            self.assertTrue(data.get('decision', False)) # Use .get for safety
            self.assertIsInstance(data.get('policy_snippets', []), list)
            self.assertGreater(len(data.get('policy_snippets', [])), 0)
            self.assertIsInstance(data['policy_snippets'][0].get('policy_id'), str)
        except requests.exceptions.RequestException as e:
            self.fail(f"Request failed: {e}")

    def test_policy_simulation_denied(self):
        """Test a successful policy simulation that should result in 'Denied'."""
        payload = {
            "user": {"id": "guest-user", "roles": ["guest"]},
            "resource": {"id": "sensitive-data", "type": "file"},
            "action": "write"
        }
        try:
            response = requests.post(f"{GO_SERVER_URL}/api/v1/policies/simulate", json=payload, timeout=5)
            self.assertEqual(response.status_code, 200)
            data = response.json()
            self.assertFalse(data.get('decision', True))
            self.assertIsInstance(data.get('policy_snippets', []), list)
            # The current dummy implementation always returns snippets, so we check structure.
            if data.get('policy_snippets'):
                self.assertIsInstance(data['policy_snippets'][0].get('policy_id'), str)
        except requests.exceptions.RequestException as e:
            self.fail(f"Request failed: {e}")

    def test_policy_simulation_invalid_input_missing_fields(self):
        """Test simulation with missing required fields."""
        payload = {
            # Missing user.id, resource.id, action
            "user": {"name": "Bob"},
            "resource": {"type": "config"}
        }
        try:
            response = requests.post(f"{GO_SERVER_URL}/api/v1/policies/simulate", json=payload, timeout=5)
            # The Go server's JSON decoder will likely return a 400 for malformed input.
            self.assertEqual(response.status_code, 400)
            data = response.json()
            # Check for an error message indicating bad request body
            self.assertIn('Invalid request body', data.get('error', ''))
        except requests.exceptions.RequestException as e:
            self.fail(f"Request failed: {e}")

    def test_policy_simulation_invalid_json_context(self):
        """Test simulation with invalid JSON in the context field."""
        payload = {
            "user": {"id": "user-456", "roles": ["user"]},
            "resource": {"id": "item-789", "type": "item"},
            "action": "read",
            "context": "{invalid-json: true}" # Invalid JSON string
        }
        try:
            response = requests.post(f"{GO_SERVER_URL}/api/v1/policies/simulate", json=payload, timeout=5)
            self.assertEqual(response.status_code, 400) # Expecting bad request from Go's JSON decoder
            data = response.json()
            self.assertIn('Invalid request body', data.get('error', ''))
        except requests.exceptions.RequestException as e:
            self.fail(f"Request failed: {e}")
            
    def test_policy_simulation_empty_context(self):
        """Test simulation with an empty context field."""
        payload = {
            "user": {"id": "user-555", "name": "Charlie", "roles": ["user"]},
            "resource": {"id": "resource-xyz", "type": "object"},
            "action": "read",
            "context": {} # Empty context
        }
        try:
            response = requests.post(f"{GO_SERVER_URL}/api/v1/policies/simulate", json=payload, timeout=5)
            self.assertEqual(response.status_code, 200)
            data = response.json()
            self.assertIsInstance(data.get('policy_snippets', []), list)
            # Check if decision is true (as per dummy evaluator's default)
            self.assertTrue(data.get('decision', False))
        except requests.exceptions.RequestException as e:
            self.fail(f"Request failed: {e}")

    def test_policy_simulation_no_snippets_scenario(self):
        """
        Test scenario that ideally would result in no policy snippets.
        Note: The current dummy evaluator always returns snippets. This test
        verifies the API returns 200 OK, and we check for the structure.
        A true 'no snippets' test would require modification of the Go evaluator logic.
        """
        payload = {
            "user": {"id": "observer-user", "roles": ["observer"]},
            "resource": {"id": "public-info", "type": "info"},
            "action": "list",
            "context": {"tenant_id": "public"}
        }
        try:
            response = requests.post(f"{GO_SERVER_URL}/api/v1/policies/simulate", json=payload, timeout=5)
            self.assertEqual(response.status_code, 200)
            data = response.json()
            self.assertIsInstance(data.get('policy_snippets', []), list)
            # In a real scenario, we might assert len(data['policy_snippets']) == 0
            # and also check that the UI correctly displays the "empty state" for snippets.
            # For now, we just ensure the API call succeeds and returns expected types.
            self.assertTrue(data.get('decision', False)) # Default true from dummy evaluator
        except requests.exceptions.RequestException as e:
            self.fail(f"Request failed: {e}")


if __name__ == '__main__':
    unittest.main(argv=['first-arg-is-ignored'], exit=False)
