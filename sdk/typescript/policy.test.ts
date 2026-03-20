// sdk/typescript/policy.test.ts

import { PolicyBuilder, Subject, Resource, Action, Condition, sendPolicyToPermify, Policy } from './policy';

// Mock for fetch API for testing sendPolicyToPermify
global.fetch = jest.fn(async (url, options) => {
    if (url.includes("mock-api.com/v1/policies")) {
        if (options.method === "POST" && options.headers["Content-Type"] === "application/json") {
            const body = JSON.parse(options.body as string);
            if (body.subjects && body.actions) { // Simple validation
                return {
                    ok: true,
                    status: 200,
                    json: async () => ({ status: "success", message: "policy received" }),
                };
            } else {
                return {
                    ok: false,
                    status: 400,
                    text: async () => "Invalid policy format",
                };
            }
        }
    }
    return {
        ok: false,
        status: 404,
        text: async () => "Not Found",
    };
}) as jest.Mock;

describe('PolicyBuilder', () => {
    // Test Case 1: Happy Path - Simple Policy
    test('should build a simple policy correctly', () => {
        const builder = new PolicyBuilder();
        const policy = builder
            .withSubject("user", "123", "member")
            .withResource("document", "doc456")
            .withAction("view")
            .withCondition("resource.owner == user.id")
            .build();

        const expectedPolicy: Policy = {
            subjects: [{ type: "user", id: "123", relation: "member" }],
            resources: [{ type: "document", id: "doc456" }],
            actions: [{ name: "view" }],
            conditions: [{ rule: "resource.owner == user.id", context: {} }]
        };
        expect(policy).toEqual(expectedPolicy);
        expect(JSON.parse(builder.buildJson())).toEqual(expectedPolicy);
    });

    // Test Case 2: Edge Case - Multiple Components
    test('should build a policy with multiple components correctly', () => {
        const builder = new PolicyBuilder();
        const policy = builder
            .withSubject("user", "user1")
            .withSubject("group", "groupA", "admin")
            .withResource("folder", "folderX")
            .withResource("file") // Resource without ID
            .withAction("read")
            .withAction("write")
            .withCondition("time.hour > 9", { time: { hour: 10 } })
            .withCondition("user.status == 'active'")
            .build();

        const expectedPolicy: Policy = {
            subjects: [
                { type: "user", id: "user1" },
                { type: "group", id: "groupA", relation: "admin" }
            ],
            resources: [
                { type: "folder", id: "folderX" },
                { type: "file" }
            ],
            actions: [
                { name: "read" },
                { name: "write" }
            ],
            conditions: [
                { rule: "time.hour > 9", context: { time: { hour: 10 } } },
                { rule: "user.status == 'active'", context: {} }
            ]
        };
        expect(policy).toEqual(expectedPolicy);
        expect(JSON.parse(builder.buildJson())).toEqual(expectedPolicy);
    });

    // Test Case 3: Empty Policy
    test('should build an empty policy when no components are added', () => {
        const builder = new PolicyBuilder();
        const policy = builder.build();
        const expectedPolicy: Policy = {};
        expect(policy).toEqual(expectedPolicy);
        expect(JSON.parse(builder.buildJson())).toEqual(expectedPolicy);
    });
});

describe('sendPolicyToPermify', () => {
    beforeEach(() => {
        (global.fetch as jest.Mock).mockClear();
    });

    // Test Case 4: sendPolicyToPermify - Success
    test('should send policy successfully and return success status', async () => {
        const policyJsonToSend = JSON.stringify({
            subjects: [{ type: "user", id: "testUser" }],
            actions: [{ name: "read" }]
        }, null, 2);

        const sendResult = await sendPolicyToPermify(policyJsonToSend, "http://mock-api.com/v1/policies", "test_api_key");

        expect(global.fetch).toHaveBeenCalledTimes(1);
        expect(global.fetch).toHaveBeenCalledWith(
            "http://mock-api.com/v1/policies",
            expect.objectContaining({
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    "Authorization": "Bearer test_api_key",
                },
                body: policyJsonToSend,
            })
        );
        expect(sendResult).toEqual({ status: "success", data: { status: "success", message: "policy received" } });
    });

    // Test Case 5: sendPolicyToPermify - Failure (Invalid policy format)
    test('should return error status on invalid policy format', async () => {
        const invalidPolicyJson = JSON.stringify({ subjects: [{ type: "user", id: "testUser" }] }, null, 2); // Missing actions

        const sendErrorResult = await sendPolicyToPermify(invalidPolicyJson, "http://mock-api.com/v1/policies");

        expect(global.fetch).toHaveBeenCalledTimes(1);
        expect(global.fetch).toHaveBeenCalledWith(
            "http://mock-api.com/v1/policies",
            expect.objectContaining({
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                },
                body: invalidPolicyJson,
            })
        );
        expect(sendErrorResult.status).toBe("error");
        expect(sendErrorResult.message).toContain("Invalid policy format");
    });
});
