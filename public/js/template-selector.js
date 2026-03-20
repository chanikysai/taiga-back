// public/js/template-selector.js

document.addEventListener('DOMContentLoaded', () => {
    const templateSelectorContainer = document.getElementById('template-selector-container');
    const apiUrl = '/api/v1/policy-templates/';

    if (!templateSelectorContainer) {
        console.error("Template selector container not found.");
        return;
    }

    // --- UI State Management ---
    const renderLoadingState = () => {
        templateSelectorContainer.innerHTML = `
            <div class="template-selector-card skeleton-card">
                <div class="skeleton-title"></div>
                <div class="skeleton-description"></div>
                <div class="skeleton-button"></div>
            </div>
            <div class="template-selector-card skeleton-card">
                <div class="skeleton-title"></div>
                <div class="skeleton-description"></div>
                <div class="skeleton-button"></div>
            </div>
            <div class="template-selector-card skeleton-card">
                <div class="skeleton-title"></div>
                <div class="skeleton-description"></div>
                <div class="skeleton-button"></div>
            </div>
        `;
    };

    const renderEmptyState = () => {
        templateSelectorContainer.innerHTML = `
            <div class="empty-state">
                <svg class="w-12 h-12 text-muted" fill="none" stroke="currentColor" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
                <p class="text-muted">No policy templates found. Please check the server configuration.</p>
            </div>
        `;
    };

    const renderErrorState = (errorMessage = "Could not load templates.") => {
        templateSelectorContainer.innerHTML = `
            <div class="error-state">
                <svg class="w-12 h-12 text-error" fill="none" stroke="currentColor" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
                <p class="text-error">${errorMessage}</p>
                <button id="retry-load-templates" class="btn btn-primary mt-4">Retry</button>
            </div>
        `;
        document.getElementById('retry-load-templates')?.addEventListener('click', fetchAndRenderTemplates);
    };

    const renderTemplateCard = (template) => `
        <div class="template-selector-card">
            <h3 class="card-title">${template.name}</h3>
            <p class="card-description">${template.description}</p>
            <button class="btn btn-secondary select-template-btn" data-template-name="${template.name}">
                Select Template
            </button>
        </div>
    `;

    const renderTemplates = (data) => {
        let html = '';
        if (data.rbac_templates && data.rbac_templates.length > 0) {
            html += '<section class="template-section"><h2>RBAC Templates</h2>';
            data.rbac_templates.forEach(template => {
                html += renderTemplateCard(template);
            });
            html += '</section>';
        }
        if (data.abac_templates && data.abac_templates.length > 0) {
            html += '<section class="template-section"><h2>ABAC Templates</h2>';
            data.abac_templates.forEach(template => {
                html += renderTemplateCard(template);
            });
            html += '</section>';
        }

        if (!html) {
            renderEmptyState();
        } else {
            templateSelectorContainer.innerHTML = html;
            // Add event listeners to select buttons
            document.querySelectorAll('.select-template-btn').forEach(button => {
                button.addEventListener('click', handleTemplateSelection);
            });
        }
    };

    // --- Event Handlers ---
    const handleTemplateSelection = (event) => {
        const templateName = event.target.dataset.templateName;
        console.log(`Template selected: ${templateName}`);
        // In a real application, this would trigger logic to load/apply the template
        alert(`You selected the "${templateName}" template. (Apply template logic would go here)`);
    };

    // --- Data Fetching ---
    const fetchAndRenderTemplates = async () => {
        renderLoadingState();
        try {
            const response = await fetch(apiUrl);
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            const data = await response.json();
            renderTemplates(data);
        } catch (error) {
            console.error("Failed to fetch policy templates:", error);
            renderErrorState(error.message);
        }
    };

    // Initial fetch
    fetchAndRenderTemplates();
});
