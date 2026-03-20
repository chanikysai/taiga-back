import pytest
import requests
import time
import json
import subprocess
import os

# Base URL for the Go backend API
# Ensure the Go server is running on this address and port
BASE_URL = "http://localhost:8080"
METRICS_API_URL = f"{BASE_URL}/api/v1/metrics"
SIMULATE_API_URL = f"{BASE_URL}/api/v1/policies/simulate"

# Global variable to hold the Go server process
go_server_process = None

# --- Helper functions for managing the Go server ---

def start_go_server():
    """Starts the Go server in a background process."""
    global go_server_process
    if go_server_process is None or go_server_process.poll() is not None:
        print("Starting Go server...")
        try:
            # Construct the command to run the server
            # Assuming the executable is 'permify' and is in the 'cmd/permify' directory
            # The command might need adjustment based on how the Go app is built/run
            # For now, assume 'go run cmd/permify/server.go' or a pre-built executable
            
            # Find the Go executable and build path
            go_executable = os.environ.get("GO_EXECUTABLE", "go") # Use 'go' if not specified
            server_command = [go_executable, "run", "cmd/permify/server.go"]

            # Use subprocess.Popen to start the server in the background
            # stdout=subprocess.PIPE and stderr=subprocess.PIPE capture output
            # bufsize=1 for line buffering
            go_server_process = subprocess.Popen(
                server_command,
                cwd=os.getcwd(), # Run from the project root
                stdout=subprocess.PIPE,
                stderr=subprocess.PIPE,
                text=True, # Decode output as text
                bufsize=1,
                preexec_fn=os.setsid # Create a new process group
            )
            print(f"Go server started with PID: {go_server_process.pid}")
            
            # Wait a bit for the server to start up
            # In a real scenario, you might poll the API endpoint until it's ready
            time.sleep(3) 
            
            # Check if the server exited prematurely
            if go_server_process.poll() is not None:
                stderr_output = go_server_process.stderr.read()
                raise RuntimeError(f"Go server failed to start. Exit code: {go_server_process.returncode}
Stderr: {stderr_output}")
            
            print("Go server started successfully.")

        except FileNotFoundError:
            pytest.fail("Go executable not found. Make sure Go is installed and in your PATH, or set GO_EXECUTABLE.")
        except Exception as e:
            pytest.fail(f"Failed to start Go server: {e}")

def stop_go_server():
    """Stops the Go server process."""
    global go_server_process
    if go_server_process and go_server_process.poll() is None:
        print(f"Stopping Go server (PID: {go_server_process.pid})...")
        try:
            # Terminate the process group to ensure all child processes are stopped
            os.killpg(os.getpgid(go_server_process.pid), 9) # SIGKILL
            go_server_process.wait(timeout=5) # Wait for process to terminate
            print("Go server stopped.")
        except ProcessLookupError:
            print("Go server process already terminated.")
        except subprocess.TimeoutExpired:
            print("Go server did not terminate gracefully, killing forcefully.")
            go_server_process.kill() # Force kill if timeout occurs
            go_server_process.wait()
        except Exception as e:
            print(f"Error stopping Go server: {e}")
        finally:
            go_server_process = None

# --- Pytest Fixtures ---

@pytest.fixture(scope="session", autouse=True)
def run_go_server():
    """Fixture to start and stop the Go server for integration tests."""
    start_go_server()
    yield # Run tests
    stop_go_server()

# --- Test Cases ---

def test_metrics_api_empty_state():
    """
    Test that the metrics endpoint returns an empty list when no policies have been evaluated.
    """
    print("
Running test_metrics_api_empty_state...")
    response = requests.get(METRICS_API_URL)
    
    assert response.status_code == 200
    metrics_data = response.json()
    assert isinstance(metrics_data, list)
    assert len(metrics_data) == 0, "Metrics list should be empty initially"
    print("test_metrics_api_empty_state passed.")

def test_metrics_api_after_simulation_success():
    """
    Test that metrics are recorded correctly after a successful policy simulation.
    """
    print("
Running test_metrics_api_after_simulation_success...")
    
    # 1. Perform a successful policy simulation
    simulation_payload = {
        "input": {
            "user": "user1",
            "action": "read",
            "resource": "document:123",
            "context": {}
        },
        "policy_config": {
            "name": "test-policy",
            "version": "v1",
            "rules": [
                {
                    "description": "Allow read if user is admin",
                    "effect": "allow",
                    "condition": "input.user == 'admin'"
                }
            ]
        }
    }
    
    try:
        sim_response = requests.post(SIMULATE_API_URL, json=simulation_payload)
        sim_response.raise_for_status() # Raise an exception for bad status codes
        sim_result = sim_response.json()

        # Assert the simulation result is as expected
        assert sim_result.get("decision") == "deny" # Based on the sample payload, user is not admin
        
        # Give the server a moment to record the metric (if async, though it's sync here)
        time.sleep(0.5) 

        # 2. Fetch metrics
        metrics_response = requests.get(METRICS_API_URL)
        metrics_response.raise_for_status()
        metrics_data = metrics_response.json()

        # 3. Assert metrics
        assert isinstance(metrics_data, list)
        assert len(metrics_data) == 1, "Expected one metric entry"

        metric = metrics_data[0]
        assert metric["decision"] == "deny" # Matches the simulation result
        assert metric["success"] is True
        assert "timestamp" in metric
        assert isinstance(metric["latency_ms"], (int, float))
        assert metric["latency_ms"] >= 0 # Latency should be non-negative
        assert "error" not in metric or metric["error"] == ""

        print("test_metrics_api_after_simulation_success passed.")

    except requests.exceptions.RequestException as e:
        pytest.fail(f"Request failed during test: {e}")
    except json.JSONDecodeError:
        pytest.fail(f"Failed to decode JSON response. Response text: {sim_response.text}")
    except Exception as e:
        pytest.fail(f"An unexpected error occurred: {e}")


def test_metrics_api_after_simulation_decode_error():
    """
    Test that metrics record a decode error for invalid simulation input.
    """
    print("
Running test_metrics_api_after_simulation_decode_error...")

    # 1. Perform a policy simulation with invalid JSON payload
    invalid_payload = "This is not valid JSON"
    
    try:
        response = requests.post(SIMULATE_API_URL, data=invalid_payload, headers={'Content-Type': 'application/json'})
        # We expect a 400 Bad Request here
        assert response.status_code == 400 
        
        # Give the server a moment to record the metric
        time.sleep(0.5)

        # 2. Fetch metrics
        metrics_response = requests.get(METRICS_API_URL)
        metrics_response.raise_for_status()
        metrics_data = metrics_response.json()

        # 3. Assert metrics
        assert isinstance(metrics_data, list)
        # We might have other metrics if other tests ran, so check for presence of decode error metric
        decode_error_metric_found = False
        for metric in metrics_data:
            if metric.get("decision") == "decode_error" and metric.get("success") is False:
                decode_error_metric_found = True
                assert "error" in metric and "invalid request body" in metric["error"].lower()
                break
        
        assert decode_error_metric_found, "Expected a 'decode_error' metric"
        print("test_metrics_api_after_simulation_decode_error passed.")

    except requests.exceptions.RequestException as e:
        pytest.fail(f"Request failed during test: {e}")
    except json.JSONDecodeError:
        pytest.fail(f"Failed to decode JSON response. Response text: {response.text}")
    except Exception as e:
        pytest.fail(f"An unexpected error occurred: {e}")

# You might want to add more tests here, such as:
# - Testing with different policy configurations.
# - Testing edge cases for policy evaluation.
# - Testing the capacity limit of the metrics store (if relevant).
