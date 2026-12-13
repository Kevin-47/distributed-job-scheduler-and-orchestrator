import { describe, expect, it } from "vitest"

import { validateWorkflowDag } from "./workflow-dag"

describe("workflow DAG validation", () => {
    it("accepts a valid acyclic workflow graph", () => {
        expect(
            validateWorkflowDag([
                { id: "build" },
                { id: "test", dependsOn: [{ stepId: "build", condition: "ON_SUCCESS" }] },
                { id: "notify", dependsOn: [{ stepId: "test", condition: "ALWAYS" }] },
            ]),
        ).toBeNull()
    })

    it("rejects empty graphs, duplicates, unknown dependencies, and cycles", () => {
        expect(validateWorkflowDag([])).toContain("At least one")
        expect(validateWorkflowDag([{ id: "a" }, { id: "a" }])).toContain("Duplicate")
        expect(validateWorkflowDag([{ id: "a", dependsOn: [{ stepId: "missing" }] }])).toContain("unknown")
        expect(validateWorkflowDag([{ id: "a", dependsOn: [{ stepId: "a" }] }])).toContain("itself")
        expect(
            validateWorkflowDag([
                { id: "a", dependsOn: [{ stepId: "b" }] },
                { id: "b", dependsOn: [{ stepId: "a" }] },
            ]),
        ).toContain("Cycle")
    })
})
