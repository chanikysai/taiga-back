document.addEventListener('DOMContentLoaded', () => {
    const form = document.getElementById('simulation-form');
    const resultsSection = document.getElementById('results-section');
    const loadingState = document.getElementById('loading-state');
    const emptyState = document.getElementById('empty-state');
    const errorState = document.getElementById('error-state');
    const errorMessage = document.getElementById('error-message');
    const simulationOutput = document.getElementById('simulation-output');
    const policyDecisionSpan = document.getElementById('policy-decision');
    const policySnippetsList = document.getElementById('policy-snippets-list');
    const retryButton = errorState.querySelector('.retry-btn');

    // Placeholder for the API endpoint URL. This will be dynamically set by the Go server.
    const API_ENDPOINT = '/api/v1/policies/simulate';

    // Function to show a specific state
    const showState = (stateToShow) => {
        loadingState.style.display = stateToShow === 'loading' ? 'flex' : 'none';
        emptyState.style.display = stateToShow === 'empty' ? 'block' : 'none';
        errorState.style.display = stateToShow === 'error' ? 'block' : 'none';
        simulationOutput.style.display = stateToShow === 'output' ? 'block' : 'none';
        resultsSection.style.display = stateToShow === 'empty' || stateToShow === 'error' || stateToShow === 'loading' || stateToShow === 'output' ? 'block' : 'none';
    };

    // Function to render simulation results
    const renderResults = (result) => {
        if (result.error) {
            errorMessage.textContent = result.error;
            showState('error');
            return;
        }

        policyDecisionSpan.textContent = result.decision ? 'Allowed' : 'Denied';
        policyDecisionSpan.className = result.decision ? 'allowed' : 'denied';

        policySnippetsList.innerHTML = ''; // Clear previous snippets
        if (result.policy_snippets && result.policy_snippets.length > 0) {
            result.policy_snippets.forEach(snippet => {
                const li = document.createElement('li');
                li.innerHTML = `
                    <strong>${snippet.policy_id} - ${snippet.rule_name || 'Unnamed Rule'}</strong>
                    <div class="rule-result">Result: ${snippet.result ? 'Matched' : 'Not Matched'}</div>
                    <div class="rule-condition">Condition: <code>${snippet.condition || 'N/A'}</code></div>
                `;
                policySnippetsList.appendChild(li);
            });
            showState('output');
        } else {
            // If no snippets but no error, show as empty or a message
            emptyState.querySelector('p').textContent = "Simulation ran, but no policy snippets were returned.";
            showState('empty');
        }
    };

    // Handle form submission
    form.addEventListener('submit', async (event) => {
        event.preventDefault();
        showState('loading');

        const formData = new FormData(form);
        const inputData = {};

        formData.forEach((value, key) => {
            // Special handling for roles and context
            if (key === 'user-roles') {
                inputData.user = { ...inputData.user, roles: value.split(',').map(role => role.trim()).filter(role => role) };
            } else if (key === 'user-id') {
                inputData.user = { ...inputData.user, id: value };
            } else if (key === 'user-name') {
                inputData.user = { ...inputData.user, name: value };
            } else if (key === 'resource-id') {
                inputData.resource = { ...inputData.resource, id: value };
            } else if (key === 'resource-type') {
                inputData.resource = { ...inputData.resource, type: value };
            } else if (key === 'context') {
                try {
                    inputData.context = JSON.parse(value);
                } catch (e) {
                    // Handle invalid JSON for context
                    errorMessage.textContent = `Invalid JSON in Context field: ${e.message}`;
                    showState('error');
                    return; // Stop submission
                }
            } else {
                inputData[key] = value; // Directly assign other fields
            }
        });

        // Ensure user and resource objects are initialized if not already
        if (!inputData.user) inputData.user = {};
        if (!inputData.resource) inputData.resource = {};

        // Remove empty string values to avoid potential backend issues
        Object.keys(inputData).forEach(key => {
            if (inputData[key] === "") {
                delete inputData[key];
            }
        });
        Object.keys(inputData.user).forEach(key => {
            if (inputData.user[key] === "" || (Array.isArray(inputData.user[key]) && inputData.user[key].length === 0)) {
                delete inputData.user[key];
            }
        });
        Object.keys(inputData.resource).forEach(key => {
            if (inputData.resource[key] === "") {
                delete inputData.resource[key];
            }
        });


        try {
            const response = await fetch(API_ENDPOINT, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify(inputData),
            });

            const result = await response.json();

            if (!response.ok) {
                // Handle HTTP errors (e.g., 4xx, 5xx)
                errorMessage.textContent = `Server error: ${response.status} ${response.statusText}. ${result.error || ''}`;
                showState('error');
                return;
            }

            renderResults(result);

        } catch (error) {
            errorMessage.textContent = `Network or request error: ${error.message}`;
            showState('error');
        }
    });

    // Retry button functionality
    retryButton.addEventListener('click', () => {
        // Resubmit the form
        form.requestSubmit();
    });

    // Initial state: show empty state until first simulation
    showState('empty');
});
