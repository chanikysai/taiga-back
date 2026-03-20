document.addEventListener('DOMContentLoaded', () => {
    const API_METRICS_URL = '/api/v1/metrics';
    const REFRESH_INTERVAL = 30000; // Refresh every 30 seconds

    // DOM Elements
    const loadingIndicator = document.getElementById('loading-indicator');
    const errorState = document.getElementById('error-state');
    const errorMessage = document.getElementById('error-message');
    const retryButton = document.getElementById('retry-button');
    const emptyState = document.getElementById('empty-state');
    const dashboardContent = document.getElementById('dashboard-content');
    const refreshButton = document.getElementById('refresh-button');
    const lastUpdatedSpan = document.getElementById('last-updated');

    // Summary Elements
    const totalEvaluationsSpan = document.getElementById('total-evaluations');
    const successRateSpan = document.getElementById('success-rate');
    const avgLatencySpan = document.getElementById('avg-latency');

    // Table Elements
    const evaluationsTableBody = document.querySelector('#evaluations-table tbody');

    let lastFetchTime = null;
    let refreshTimer = null;

    // --- State Management Functions ---
    function showLoadingState() {
        loadingIndicator.style.display = 'block';
        errorState.style.display = 'none';
        emptyState.style.display = 'none';
        dashboardContent.style.display = 'none';
    }

    function showErrorState(message) {
        loadingIndicator.style.display = 'none';
        errorState.style.display = 'block';
        emptyState.style.display = 'none';
        dashboardContent.style.display = 'none';
        errorMessage.textContent = message || 'An unexpected error occurred.';
    }

    function showEmptyState() {
        loadingIndicator.style.display = 'none';
        errorState.style.display = 'none';
        emptyState.style.display = 'block';
        dashboardContent.style.display = 'none';
    }

    function showContentState() {
        loadingIndicator.style.display = 'none';
        errorState.style.display = 'none';
        emptyState.style.display = 'none';
        dashboardContent.style.display = 'block';
    }

    // --- Data Fetching and Processing ---
    async function fetchMetrics() {
        showLoadingState();
        try {
            const response = await fetch(API_METRICS_URL);
            if (!response.ok) {
                let errorMsg = `HTTP error! status: ${response.status}`;
                try {
                    const errorData = await response.json();
                    errorMsg = errorData.message || JSON.stringify(errorData);
                } catch (e) {
                    // Ignore if response is not JSON
                }
                throw new Error(errorMsg);
            }
            const metricsData = await response.json();
            renderDashboard(metricsData);
            lastFetchTime = new Date();
            updateLastUpdated();
        } catch (error) {
            console.error('Failed to fetch metrics:', error);
            showErrorState(error.message);
        }
    }

    function renderDashboard(metrics) {
        if (!metrics || metrics.length === 0) {
            showEmptyState();
            return;
        }

        showContentState();

        // Calculate summary statistics
        const totalEvaluations = metrics.length;
        let successfulEvaluations = 0;
        let totalLatencyMs = 0;
        let errors = 0;

        metrics.forEach(metric => {
            if (metric.success) {
                successfulEvaluations++;
                totalLatencyMs += metric.latencyMs;
            } else {
                errors++;
            }
        });

        const successRate = totalEvaluations > 0 ? (successfulEvaluations / totalEvaluations) * 100 : 0;
        const avgLatency = totalEvaluations > 0 ? totalLatencyMs / totalEvaluations : 0;

        totalEvaluationsSpan.textContent = totalEvaluations;
        successRateSpan.textContent = `${successRate.toFixed(1)}%`;
        avgLatencySpan.textContent = `${avgLatency.toFixed(2)} ms`;

        // Render recent evaluations table
        renderEvaluationsTable(metrics);
    }

    function renderEvaluationsTable(metrics) {
        evaluationsTableBody.innerHTML = ''; // Clear existing rows
        // Display only the latest N (e.g., 10) for table view, or all if less than N
        const displayMetrics = metrics.slice(-10); // Show last 10

        displayMetrics.forEach(metric => {
            const row = evaluationsTableBody.insertRow();
            row.insertCell(0).textContent = new Date(metric.timestamp).toLocaleString();
            row.insertCell(1).textContent = metric.decision || 'N/A';
            
            const successCell = row.insertCell(2);
            successCell.textContent = metric.success ? 'Yes' : 'No';
            if (!metric.success) {
                successCell.classList.add('failed');
            }

            row.insertCell(3).textContent = metric.latencyMs.toFixed(2);
            row.insertCell(4).textContent = metric.error || '-';
        });
    }

    function updateLastUpdated() {
        if (lastFetchTime) {
            lastUpdatedSpan.textContent = `Last updated: ${lastFetchTime.toLocaleTimeString()}`;
        }
    }

    // --- Event Listeners ---
    refreshButton.addEventListener('click', fetchMetrics);
    retryButton.addEventListener('click', fetchMetrics);

    // --- Auto-refresh ---
    function startAutoRefresh() {
        if (refreshTimer) clearInterval(refreshTimer);
        refreshTimer = setInterval(fetchMetrics, REFRESH_INTERVAL);
    }

    // --- Initialization ---
    function initializeDashboard() {
        fetchMetrics(); // Initial fetch
        startAutoRefresh();
    }

    initializeDashboard();
});
