// public/js/performance_benchmarker.js

document.addEventListener('DOMContentLoaded', () => {
    const benchmarkForm = document.getElementById('benchmark-form');
    const resultsSection = document.getElementById('results-section');
    const loadingState = document.getElementById('loading-state');
    const emptyState = document.getElementById('empty-state');
    const errorState = document.getElementById('error-state');
    const errorMessageElem = document.getElementById('error-message');
    const benchmarkOutput = document.getElementById('benchmark-output');
    const retryButton = errorState.querySelector('.retry-btn');

    // Output elements
    const totalRequestsElem = document.getElementById('total-requests');
    const successCountElem = document.getElementById('success-count');
    const errorCountElem = document.getElementById('error-count');
    const totalDurationElem = document.getElementById('total-duration');
    const averageLatencyElem = document.getElementById('average-latency');
    const throughputElem = document.getElementById('throughput');

    function showState(state) {
        loadingState.style.display = 'none';
        emptyState.style.display = 'none';
        errorState.style.display = 'none';
        benchmarkOutput.style.display = 'none';

        resultsSection.style.display = 'block';

        if (state === 'loading') {
            loadingState.style.display = 'block';
        } else if (state === 'empty') {
            emptyState.style.display = 'block';
        } else if (state === 'error') {
            errorState.style.display = 'block';
        } else if (state === 'results') {
            benchmarkOutput.style.display = 'block';
        }
    }

    // Initial state
    showState('empty');

    async function runBenchmark(event) {
        event.preventDefault();
        showState('loading');

        const formData = new FormData(benchmarkForm);
        const simulationInput = {
            user: {
                id: formData.get('user-id'),
                name: formData.get('user-name'),
                roles: formData.get('user-roles').split(',').map(role => role.trim()).filter(role => role !== '')
            },
            resource: {
                id: formData.get('resource-id'),
                type: formData.get('resource-type')
            },
            action: formData.get('action'),
            context: {}
        };

        const contextStr = formData.get('context');
        if (contextStr) {
            try {
                simulationInput.context = JSON.parse(contextStr);
            } catch (e) {
                showState('error');
                errorMessageElem.textContent = 'Invalid Context JSON: ' + e.message;
                return;
            }
        }

        const benchmarkPayload = {
            simulation_input: simulationInput,
            num_requests: parseInt(formData.get('num-requests'), 10),
            concurrency: parseInt(formData.get('concurrency'), 10)
        };

        try {
            const response = await fetch('/api/v1/policies/benchmark', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify(benchmarkPayload)
            });

            if (!response.ok) {
                const errorData = await response.text();
                throw new Error(`HTTP error! Status: ${response.status}, Message: ${errorData}`);
            }

            const result = await response.json();
            displayResults(result);
            showState('results');

        } catch (error) {
            console.error('Error running benchmark:', error);
            showState('error');
            errorMessageElem.textContent = error.message;
        }
    }

    function displayResults(result) {
        totalRequestsElem.textContent = result.total_requests;
        successCountElem.textContent = result.success_count;
        errorCountElem.textContent = result.error_count;
        totalDurationElem.textContent = result.total_duration_ms.toFixed(2);
        averageLatencyElem.textContent = result.average_latency_ms.toFixed(2);
        throughputElem.textContent = result.throughput_rps.toFixed(2);
    }

    benchmarkForm.addEventListener('submit', runBenchmark);
    retryButton.addEventListener('click', runBenchmark); // Allow retrying from error state
});