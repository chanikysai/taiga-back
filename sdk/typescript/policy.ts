// sdk/typescript/policy.ts

export interface Subject {
    type: string;
    id: string;
    relation?: string;
}

export interface Resource {
    type: string;
    id?: string;
}

export interface Action {
    name: string;
}

export interface Condition {
    rule: string;
    context?: { [key: string]: any };
}

export interface Policy {
    subjects?: Subject[];
    resources?: Resource[];
    actions?: Action[];
    conditions?: Condition[];
}

export class PolicyBuilder {
    private _policy: Policy;

    constructor() {
        this._policy = {};
    }

    public withSubject(type: string, id: string, relation?: string): PolicyBuilder {
        if (!this._policy.subjects) {
            this._policy.subjects = [];
        }
        this._policy.subjects.push({ type, id, relation });
        return this;
    }

    public withResource(type: string, id?: string): PolicyBuilder {
        if (!this._policy.resources) {
            this._policy.resources = [];
        }
        this._policy.resources.push({ type, id });
        return this;
    }

    public withAction(name: string): PolicyBuilder {
        if (!this._policy.actions) {
            this._policy.actions = [];
        }
        this._policy.actions.push({ name });
        return this;
    }

    public withCondition(rule: string, context?: { [key: string]: any }): PolicyBuilder {
        if (!this._policy.conditions) {
            this._policy.conditions = [];
        }
        this._policy.conditions.push({ rule, context: context || {} });
        return this;
    }

    public build(): Policy {
        return this._policy;
    }

    public buildJson(): string {
        return JSON.stringify(this._policy, null, 2);
    }
}

export async function sendPolicyToPermify(
    policyJson: string,
    apiUrl: string = "http://localhost:8080/v1/policies",
    apiKey: string | null = null
): Promise<{ status: string; data?: any; message?: string }> {
    console.log(`Sending policy to Permify API at ${apiUrl}:`);
    console.log(policyJson);

    try {
        const headers: HeadersInit = {
            "Content-Type": "application/json",
        };
        if (apiKey) {
            (headers as { [key: string]: string })["Authorization"] = `Bearer ${apiKey}`;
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
    } catch (error: any) {
        console.error(`Error sending policy to Permify API: ${error.message}`);
        return { status: "error", message: error.message };
    }
}
