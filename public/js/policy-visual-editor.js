// Mock data for policy elements
let policyElements = [];
let nextElementId = 1;

function createPolicyElement(type, properties = {}) {
    const id = `element-${nextElementId++}`;
    const element = { id, type, properties: { ...properties } };
    policyElements.push(element);
    return element;
}

function renderPolicyElements() {
    const canvas = document.getElementById('policy-canvas');
    const emptyState = document.getElementById('policy-empty-state');
    if (policyElements.length === 0) {
        emptyState.style.display = 'flex';
        canvas.innerHTML = ''; // Clear any residual elements
    } else {
        emptyState.style.display = 'none';
        canvas.innerHTML = ''; // Clear existing before re-rendering
        policyElements.forEach(element => {
            const ruleElement = document.createElement('div');
            ruleElement.classList.add('policy-rule');
            ruleElement.setAttribute('data-id', element.id);
            ruleElement.setAttribute('draggable', 'true'); // Make rules draggable too

            let html = `<h4>${element.type.charAt(0).toUpperCase() + element.type.slice(1)} Rule</h4>`;
            for (const prop in element.properties) {
                if (element.properties[prop]) {
                    html += `<div class="rule-element">
                                <svg class="icon icon-${element.type}"></svg>
                                <span>${prop}: ${element.properties[prop]}</span>
                            </div>`;
                }
            }
            ruleElement.innerHTML = html;
            canvas.appendChild(ruleElement);
        });
    }
}

function updateDetailsPanel(elementData) {
    const detailsContent = document.getElementById('policy-details-content');
    detailsContent.innerHTML = ''; // Clear previous content

    const title = document.createElement('h3');
    title.textContent = `${elementData.type.charAt(0).toUpperCase() + elementData.type.slice(1)} Properties`;
    detailsContent.appendChild(title);

    // Create form inputs based on element type and existing properties
    if (elementData.type === 'subject') {
        detailsContent.innerHTML += `
            <label for="subject-type">Type:</label>
            <input type="text" id="subject-type" value="${elementData.properties.type || ''}" data-property="type">

            <label for="subject-id">ID:</label>
            <input type="text" id="subject-id" value="${elementData.properties.id || ''}" data-property="id">
        `;
    } else if (elementData.type === 'resource') {
        detailsContent.innerHTML += `
            <label for="resource-type">Type:</label>
            <input type="text" id="resource-type" value="${elementData.properties.type || ''}" data-property="type">

            <label for="resource-id">ID:</label>
            <input type="text" id="resource-id" value="${elementData.properties.id || ''}" data-property="id">
        `;
    } else if (elementData.type === 'action') {
        detailsContent.innerHTML += `
            <label for="action-name">Name:</label>
            <input type="text" id="action-name" value="${elementData.properties.name || ''}" data-property="name">
        `;
    } else if (elementData.type === 'condition') {
        detailsContent.innerHTML += `
            <label for="condition-expression">Expression:</label>
            <textarea id="condition-expression" data-property="expression">${elementData.properties.expression || ''}</textarea>
        `;
    }

    // Add event listeners to inputs to update element data
    detailsContent.querySelectorAll('input, textarea').forEach(input => {
        input.addEventListener('input', (e) => {
            const property = e.target.getAttribute('data-property');
            const elementId = detailsContent.dataset.elementId;
            const element = policyElements.find(el => el.id === elementId);
            if (element && element.properties) {
                element.properties[property] = e.target.value;
                // Update the visual representation on the canvas
                const canvasRuleElement = document.querySelector(`.policy-rule[data-id="${elementId}"]`);
                if (canvasRuleElement) {
                    const propertyLabel = canvasRuleElement.querySelector(`span:contains("${property}:")`); // Simple text search
                    if (propertyLabel) {
                        propertyLabel.textContent = `${property}: ${e.target.value}`;
                    } else {
                        // If the property didn't exist visually, add it
                        const propHtml = `<div class="rule-element">
                                            <svg class="icon icon-${element.type}"></svg>
                                            <span>${property}: ${e.target.value}</span>
                                          </div>`;
                        canvasRuleElement.insertAdjacentHTML('beforeend', propHtml);
                    }
                }
            }
        });
    });
}


function initializeDragAndDrop() {
    const canvas = document.getElementById('policy-canvas');
    const elements = document.querySelectorAll('.draggable');
    let draggedItem = null;
    let isDraggingRule = false; // To differentiate between dragging element from sidebar and rule from canvas

    // Dragging from sidebar
    elements.forEach(element => {
        element.addEventListener('dragstart', (e) => {
            draggedItem = element;
            e.dataTransfer.effectAllowed = 'copy';
            e.dataTransfer.setData('text/plain', element.dataset.type);
            setTimeout(() => element.style.opacity = '0.5', 0);
            isDraggingRule = false;
        });

        element.addEventListener('dragend', () => {
            setTimeout(() => {
                draggedItem.style.opacity = '1';
                draggedItem = null;
            }, 0);
        });
    });

    // Dropping onto canvas
    canvas.addEventListener('dragover', (e) => {
        e.preventDefault(); // Necessary to allow dropping
        e.dataTransfer.dropEffect = 'copy';
    });

    canvas.addEventListener('drop', (e) => {
        e.preventDefault();
        const elementType = e.dataTransfer.getData('text/plain');
        const rect = canvas.getBoundingClientRect();
        const x = e.clientX - rect.left;
        const y = e.clientY - rect.top;

        if (elementType) {
            // Create a new policy element
            const newElement = createPolicyElement(elementType);
            newElement.properties = {}; // Initialize properties
            // Set default properties based on type
            if (elementType === 'subject') newElement.properties = { type: '', id: '' };
            if (elementType === 'resource') newElement.properties = { type: '', id: '' };
            if (elementType === 'action') newElement.properties = { name: '' };
            if (elementType === 'condition') newElement.properties = { expression: '' };

            policyElements[policyElements.length - 1] = newElement; // Update the last created element
            renderPolicyElements();
            // Re-attach listeners after rendering
            attachRuleEventListeners();
        }
    });

    // Dragging existing rules from canvas (for reordering or editing)
    canvas.addEventListener('dragstart', (e) => {
        if (e.target.classList.contains('policy-rule')) {
            draggedItem = e.target;
            e.dataTransfer.effectAllowed = 'move';
            e.dataTransfer.setData('text/plain', e.target.dataset.id);
            isDraggingRule = true;
            setTimeout(() => draggedItem.style.opacity = '0.5', 0);
        }
    });

    canvas.addEventListener('dragover', (e) => {
        if (isDraggingRule) {
            e.preventDefault();
            e.dataTransfer.dropEffect = 'move';
        }
    });

    canvas.addEventListener('drop', (e) => {
        if (isDraggingRule) {
            e.preventDefault();
            const targetElementId = e.dataTransfer.getData('text/plain');
            const draggedRuleId = draggedItem.dataset.id;

            // Find indices of dragged and target elements
            const draggedIndex = policyElements.findIndex(el => el.id === draggedRuleId);
            const targetElement = policyElements.find(el => el.id === targetElementId);
            const targetIndex = policyElements.findIndex(el => el.id === targetElementId);

            if (draggedIndex !== -1 && targetIndex !== -1) {
                // Remove from current position
                const [draggedRule] = policyElements.splice(draggedIndex, 1);
                // Insert at target position
                policyElements.splice(targetIndex, 0, draggedRule);
                renderPolicyElements();
                attachRuleEventListeners();
            }
        }
    });

    canvas.addEventListener('dragend', () => {
        if (draggedItem) {
            setTimeout(() => {
                draggedItem.style.opacity = '1';
                draggedItem = null;
                isDraggingRule = false;
            }, 0);
        }
    });
}

function attachRuleEventListeners() {
    document.querySelectorAll('.policy-rule').forEach(ruleElement => {
        ruleElement.addEventListener('click', () => {
            const elementId = ruleElement.dataset.id;
            const elementData = policyElements.find(el => el.id === elementId);
            if (elementData) {
                const detailsPanel = document.getElementById('policy-details-panel');
                const detailsContent = document.getElementById('policy-details-content');
                detailsContent.dataset.elementId = elementId; // Store which element is selected
                updateDetailsPanel(elementData);
                detailsPanel.style.display = 'block'; // Show details panel
            }
        });

        // Add drag events for rules themselves if needed for reordering
        ruleElement.addEventListener('dragstart', (e) => {
             draggedItem = ruleElement;
             e.dataTransfer.effectAllowed = 'move';
             e.dataTransfer.setData('text/plain', ruleElement.dataset.id);
             isDraggingRule = true;
             setTimeout(() => ruleElement.style.opacity = '0.5', 0);
        });
         ruleElement.addEventListener('dragend', (e) => {
             if (draggedItem) {
                setTimeout(() => {
                    draggedItem.style.opacity = '1';
                    draggedItem = null;
                    isDraggingRule = false;
                }, 0);
            }
        });
    });
}

function setupDetailsPanelInputListeners() {
    const detailsContent = document.getElementById('policy-details-content');
    detailsContent.addEventListener('input', (e) => {
        if (e.target.tagName === 'INPUT' || e.target.tagName === 'TEXTAREA') {
            const elementId = detailsContent.dataset.elementId;
            const property = e.target.getAttribute('data-property');
            const element = policyElements.find(el => el.id === elementId);
            if (element && element.properties) {
                element.properties[property] = e.target.value;

                // Update visual representation on canvas
                const canvasRuleElement = document.querySelector(`.policy-rule[data-id="${elementId}"]`);
                if (canvasRuleElement) {
                    const propDiv = canvasRuleElement.querySelector(`span:contains("${property}:")`); // Simple text search might not be robust, better to use specific data attributes if possible
                    if (propDiv) {
                        propDiv.textContent = `${property}: ${e.target.value}`;
                    } else {
                        // If the property wasn't visually present, add it
                        const newPropHtml = `<div class="rule-element">
                                                <svg class="icon icon-${element.type}"></svg>
                                                <span>${property}: ${e.target.value}</span>
                                             </div>`;
                        canvasRuleElement.insertAdjacentHTML('beforeend', newPropHtml);
                    }
                }
            }
        }
    });
}


document.addEventListener('DOMContentLoaded', () => {
    renderPolicyElements();
    initializeDragAndDrop();
    setupDetailsPanelInputListeners();

    // Event listener for "Add Rule" button in empty state
    document.querySelector('#policy-empty-state .btn').addEventListener('click', () => {
        const newElement = createPolicyElement('subject'); // Default to subject
        newElement.properties = { type: '', id: '' };
        policyElements[policyElements.length - 1] = newElement;
        renderPolicyElements();
        attachRuleEventListeners();
        updateDetailsPanel(newElement); // Show details for the new element
    });

    // Event listeners for Save and Load buttons
    document.getElementById('save-policy-btn').addEventListener('click', async () => {
        const loadingOverlay = document.getElementById('loading-overlay');
        loadingOverlay.style.display = 'flex';
        document.getElementById('error-overlay').style.display = 'none';

        try {
            const response = await fetch('/taiga/api/policies/', { // Assuming this API endpoint exists
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'X-CSRFToken': getCookie('csrftoken') // Need a function to get CSRF token
                },
                body: JSON.stringify({ policies: policyElements }) // Send the current state
            });

            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            alert('Policy saved successfully!');
        } catch (error) {
            console.error('Error saving policy:', error);
            document.getElementById('error-overlay').style.display = 'flex';
            document.getElementById('error-overlay').querySelector('p').textContent = 'Error saving policy. Please try again.';
        } finally {
            loadingOverlay.style.display = 'none';
        }
    });

    document.getElementById('load-policy-btn').addEventListener('click', async () => {
        const loadingOverlay = document.getElementById('loading-overlay');
        loadingOverlay.style.display = 'flex';
        document.getElementById('error-overlay').style.display = 'none';

        try {
            const response = await fetch('/taiga/api/policies/', { // Assuming this API endpoint exists
                method: 'GET',
                headers: {
                    'Content-Type': 'application/json',
                    'X-CSRFToken': getCookie('csrftoken')
                }
            });

            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            const data = await response.json();
            if (data.policies && Array.isArray(data.policies)) {
                policyElements = data.policies.map(p => ({
                    ...p,
                    // Ensure properties exist even if empty in saved data
                    properties: {
                        type: p.properties?.type || '',
                        id: p.properties?.id || '',
                        name: p.properties?.name || '',
                        expression: p.properties?.expression || ''
                    }
                }));
                nextElementId = (policyElements.reduce((maxId, el) => Math.max(maxId, parseInt(el.id.split('-')[1] || '0')), 0)) + 1;
                renderPolicyElements();
                attachRuleEventListeners();
            } else {
                // Handle case where API returns no policies or unexpected format
                policyElements = [];
                renderPolicyElements();
                alert('No policies found or invalid data format.');
            }
        } catch (error) {
            console.error('Error loading policy:', error);
            document.getElementById('error-overlay').style.display = 'flex';
            document.getElementById('error-overlay').querySelector('p').textContent = 'Error loading policy. Please try again.';
        } finally {
            loadingOverlay.style.display = 'none';
        }
    });

    document.getElementById('retry-load-btn').addEventListener('click', () => {
        document.getElementById('error-overlay').style.display = 'none';
        document.getElementById('load-policy-btn').click(); // Trigger load again
    });

    // Basic implementation for getCookie (needed for CSRF)
    function getCookie(name) {
        let cookieValue = null;
        if (document.cookie && document.cookie !== '') {
            const cookies = document.cookie.split(';');
            for (let i = 0; i < cookies.length; i++) {
                const cookie = cookies[i].trim();
                if (cookie.substring(0, name.length + 1) === (name + '=')) {
                    cookieValue = decodeURIComponent(cookie.substring(name.length + 1));
                    break;
                }
            }
        }
        return cookieValue;
    }
});

// Simple polyfill for String.prototype.contains for older environments or testing
if (!String.prototype.contains) {
    String.prototype.contains = function(subString) {
        return this.indexOf(subString) > -1;
    };
}
