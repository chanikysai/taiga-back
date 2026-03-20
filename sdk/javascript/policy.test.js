const { PolicyBuilder, Subject, Resource, Action, Condition, sendPolicyToPermify } = require('./policy.js');

// Mock for fetch API for testing sendPolicyToPermify
global.fetch = async (url, options) => {
    if (url.includes("mock-api.com/v1/policies")) {
        if (options.method === "POST" && options.headers["Content-Type"] === "application/json") {
            const body = JSON.parse(options.body);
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
};

function assertDeepEqual(a, b, message) {
    const aStr = JSON.stringify(a, null, 2);
    const bStr = JSON.stringify(b, null, 2);
    if (aStr !== bStr) {
        console.error(`❌ Test Failed: ${message}`);
        console.error("Expected:", aStr);
        console.error("Got:", bStr);
        process.exit(1);
    }
    console.log(`✅ Test Passed: ${message}`);
}

async function runTests() {
    console.log("Running JavaScript SDK Policy Tests...");

    // Test Case 1: Happy Path - Simple Policy
    let builder1 = new PolicyBuilder();
    let policy1 = builder1
        .withSubject("user", "123", "member")
        .withResource("document", "doc456")
        .withAction("view")
        .withCondition("resource.owner == user.id")
        .build();

    let expectedPolicy1 = {
        subjects: [{ type: "user", id: "123", relation: "member" }],
        resources: [{ type: "document", id: "doc456" }],
        actions: [{ name: "view" }],
        conditions: [{ rule: "resource.owner == user.id", context: {} }]
    };
    assertDeepEqual(policy1, expectedPolicy1, "Happy Path - Simple Policy Build");
    assertDeepEqual(JSON.parse(builder1.buildJson()), expectedPolicy1, "Happy Path - Simple Policy Build JSON");

    // Test Case 2: Edge Case - Multiple Components
    let builder2 = new PolicyBuilder();
    let policy2 = builder2
        .withSubject("user", "user1")
        .withSubject("group", "groupA", "admin")
        .withResource("folder", "folderX")
        .withResource("file") // Resource without ID
        .withAction("read")
        .withAction("write")
        .withCondition("time.hour > 9", { time: { hour: 10 } })
        .withCondition("user.status == 'active'")
        .build();

    let expectedPolicy2 = {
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
    assertDeepEqual(policy2, expectedPolicy2, "Edge Case - Multiple Components Policy Build");
    assertDeepEqual(JSON.parse(builder2.buildJson()), expectedPolicy2, "Edge Case - Multiple Components Policy Build JSON");

    // Test Case 3: Empty Policy
    let builder3 = new PolicyBuilder();
    let policy3 = builder3.build();
    let expectedPolicy3 = {};
    assertDeepEqual(policy3, expectedPolicy3, "Empty Policy Build");
    assertDeepEqual(JSON.parse(builder3.buildJson()), expectedPolicy3, "Empty Policy Build JSON");

    // Test Case 4: sendPolicyToPermify - Success
    let policyJsonToSend = JSON.stringify({
        subjects: [{ type: "user", id: "testUser" }],
        actions: [{ name: "read" }]
    }, null, 2);
    let sendResult = await sendPolicyToPermify(policyJsonToSend, "http://mock-api.com/v1/policies", "test_api_key");
    assertDeepEqual(sendResult, { status: "success", data: { status: "success", message: "policy received" } }, "sendPolicyToPermify - Success");

    // Test Case 5: sendPolicyToPermify - Failure (Invalid policy format)
    let invalidPolicyJson = JSON.stringify({ subjects: [{ type: "user", id: "testUser" }] }, null, 2); // Missing actions
    let sendErrorResult = await sendPolicyToPermify(invalidPolicyJson, "http://mock-api.com/v1/policies");
    assertDeepEqual(sendErrorResult.status, "error", "sendPolicyToPermify - Failure Status");
    if (!sendErrorResult.message.includes("Invalid policy format")) {
        console.error(`❌ Test Failed: sendPolicyToPermify - Failure Message. Expected "Invalid policy format", Got "${sendErrorResult.message}"`);
        process.exit(1);
    }
    console.log(`✅ Test Passed: sendPolicyToPermify - Failure Message (contains "Invalid policy format")`);

    console.log("\nAll JavaScript SDK Policy Tests Finished.");
}

runTests();
