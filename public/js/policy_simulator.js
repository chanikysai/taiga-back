document.addEventListener('DOMContentLoaded', () => {
    const form = document.getElementById('policy-simulation-form');
    const simulateButton = document.getElementById('simulate-button');
    const loadingState = document.getElementById('loading-state');
    const errorState = document.getElementById('error-state');
    const errorMessage = errorState.querySelector('.error-message');
    const retryButton = errorState.querySelector('.retry-button');
    const emptyState = document.getElementById('empty-state');
    const resultsDisplay = document.getElementById('results-display');
    const decisionText = resultsDisplay.querySelector('.decision-text');
    const policySnippetsList = resultsDisplay.querySelector('.policy-snippets-list');

    // Initial state setup
    showState(emptyState);

    form.addEventListener('submit', async (event) => {
        event.preventDefault();
        await runSimulation();
    });

    retryButton.addEventListener('click', async () => {
        await runSimulation();
    });

    async function runSimulation() {
        showState(loadingState);
        simulateButton.disabled = true;

        const userId = document.getElementById('user-id').value;
        const userName = document.getElementById('user-name').value;
        const userRoles = document.getElementById('user-roles').value
            .split(',')
            .map(role => role.trim())
            .filter(role => role !== '');
        const resourceId = document.getElementById('resource-id').value;
        const resourceType = document.getElementById('resource-type').value;
        const action = document.getElementById('action').value;
        const contextInput = document.getElementById('context').value;

        let context = {};
        if (contextInput) {
            try {
                context = JSON.parse(contextInput);
            } catch (e) {
                displayError('Invalid JSON in Context field.');
                return;
            }
        }

        const simulationInput = {
            user: {
                id: userId,
                name: userName,
                roles: userRoles
            },
            resource: {
                id: resourceId,
                type: resourceType
            },
            action: action,
            context: context
        };

        try {
            const response = await fetch('/api/v1/policies/simulate', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify(simulationInput)
            });

            if (!response.ok) {
                const errorData = await response.text();
                throw new Error(`Server error: ${response.status} ${response.statusText} - ${errorData}`);
            }

            const result = await response.json();
            displayResults(result);

        } catch (error) {
            console.error('Simulation failed:', error);
            displayError(error.message);
        } finally {
            simulateButton.disabled = false;
        }
    }

    function showState(stateElement) {
        // Hide all possible states
        loadingState.classList.add('hidden');
        errorState.classList.add('hidden');
        emptyState.classList.add('hidden');
        resultsDisplay.classList.add('hidden');
        
        // Show the desired state
        stateElement.classList.remove('hidden');
    }

    function displayResults(result) {
        showState(resultsDisplay);

        decisionText.textContent = result.decision ? 'Decision: ALLOWED' : 'Decision: DENIED';
        decisionText.classList.remove('allowed', 'denied');
        decisionText.classList.add(result.decision ? 'allowed' : 'denied');

        policySnippetsList.innerHTML = '';
        if (result.policy_snippets && result.policy_snippets.length > 0) {
            result.policy_snippets.forEach(snippet => {
                const li = document.createElement('li');
                li.innerHTML = `
                    <strong>Policy ID:</strong> ${snippet.policy_id || 'N/A'}<br>
                    <strong>Rule Name:</strong> ${snippet.rule_name || 'N/A'}<br>
                    <strong>Result:</strong> ${snippet.result ? 'Matched' : 'Not Matched'}<br>
                    <strong>Condition:</strong> <code class="condition">${snippet.condition || 'N/A'}</code>
                `;
                policySnippetsList.appendChild(li);
            });
        } else {
            policySnippetsList.innerHTML = '<li>No relevant policy snippets found.</li>';
        }
        
        if (result.error) {
            // Display error message from backend simulation if present
            const errorLi = document.createElement('li');
            errorLi.style.color = 'var(--color-error)';
            errorLi.innerHTML = `<strong>Backend Error:</strong> ${result.error}`;
            policySnippetsList.appendChild(errorLi);
        }
    }

    function displayError(message) {
        showState(errorState);
        errorMessage.textContent = `Simulation Error: ${message}. Please check your inputs or try again.`;
    }
});
