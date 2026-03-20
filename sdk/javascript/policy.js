class Subject {
    constructor(type, id, relation = null) {
        this.type = type;
        this.id = id;
        this.relation = relation;
    }

    toObject() {
        const obj = { type: this.type, id: this.id };
        if (this.relation) {
            obj.relation = this.relation;
        }
        return obj;
    }
}

class Resource {
    constructor(type, id = null) {
        this.type = type;
        this.id = id;
    }

    toObject() {
        const obj = { type: this.type };
        if (this.id) {
            obj.id = this.id;
        }
        return obj;
    }
}

class Action {
    constructor(name) {
        this.name = name;
    }

    toObject() {
        return { name: this.name };
    }
}

class Condition {
    constructor(rule, context = {}) {
        this.rule = rule;
        this.context = context;
    }

    toObject() {
        return { rule: this.rule, context: this.context };
    }
}

class PolicyBuilder {
    constructor() {
        this._subjects = [];
        this._resources = [];
        this._actions = [];
        this._conditions = [];
    }

    withSubject(type, id, relation = null) {
        this._subjects.push(new Subject(type, id, relation));
        return this;
    }

    withResource(type, id = null) {
        this._resources.push(new Resource(type, id));
        return this;
    }

    withAction(name) {
        this._actions.push(new Action(name));
        return this;
    }

    withCondition(rule, context = {}) {
        this._conditions.push(new Condition(rule, context));
        return this;
    }

    build() {
        const policy = {};
        if (this._subjects.length > 0) {
            policy.subjects = this._subjects.map(s => s.toObject());
        }
        if (this._resources.length > 0) {
            policy.resources = this._resources.map(r => r.toObject());
        }
        if (this._actions.length > 0) {
            policy.actions = this._actions.map(a => a.toObject());
        }
        if (this._conditions.length > 0) {
            policy.conditions = this._conditions.map(c => c.toObject());
        }
        return policy;
    }

    buildJson() {
        return JSON.stringify(this.build(), null, 2);
    }
}

async function sendPolicyToPermify(policyJson, apiUrl = "http://localhost:8080/v1/policies", apiKey = null) {
    console.log(`Sending policy to Permify API at ${apiUrl}:`);
    console.log(policyJson);

    // In a real scenario, this would involve an HTTP POST request.
    // using fetch API as it's standard in modern JS environments (browsers/Node.js >= 18)
    try {
        const headers = {
            "Content-Type": "application/json",
        };
        if (apiKey) {
            headers["Authorization"] = `Bearer ${apiKey}`;
        }

        const response = await fetch(apiUrl, {
            method: "POST",
            headers: headers,
            body: policyJson,
        });

        if (!response.ok) {
            const errorText = await response.text();
            throw new Error(`Permify API returned status ${response.status}: ${errorText}`);
        }

        const responseData = await response.json();
        console.log("Policy successfully sent to Permify API.");
        return { status: "success", data: responseData };
    } catch (error) {
        console.error(`Error sending policy to Permify API: ${error.message}`);
        return { status: "error", message: error.message };
    }
}

// For Node.js environment, export the classes and functions
if (typeof module !== 'undefined' && module.exports) {
    module.exports = {
        Subject,
        Resource,
        Action,
        Condition,
        PolicyBuilder,
        sendPolicyToPermify
    };
}
