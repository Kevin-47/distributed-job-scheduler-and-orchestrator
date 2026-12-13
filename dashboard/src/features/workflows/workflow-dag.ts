export type DagCondition = "ON_SUCCESS" | "ON_FAILURE" | "ALWAYS"

export interface DagDependency {
    stepId: string
    condition?: DagCondition
}

export interface DagStep {
    id: string
    dependsOn?: DagDependency[]
}

export function validateWorkflowDag(steps: DagStep[]): string | null {
    if (steps.length === 0) return "At least one workflow step is required."

    const ids = new Set<string>()
    for (const step of steps) {
        const trimmed = step.id.trim()
        if (!trimmed || trimmed !== step.id) return `Invalid step id: "${step.id}".`
        if (ids.has(trimmed)) return `Duplicate step id: "${trimmed}".`
        ids.add(trimmed)
    }

    const inDegree = new Map<string, number>()
    const adjacency = new Map<string, string[]>()
    for (const id of ids) {
        inDegree.set(id, 0)
        adjacency.set(id, [])
    }

    for (const step of steps) {
        const seen = new Set<string>()
        for (const dep of step.dependsOn ?? []) {
            if (dep.stepId === step.id) return `Step "${step.id}" cannot depend on itself.`
            if (!ids.has(dep.stepId)) return `Step "${step.id}" references unknown dependency "${dep.stepId}".`
            if (seen.has(dep.stepId)) return `Step "${step.id}" has duplicate dependency "${dep.stepId}".`
            seen.add(dep.stepId)
            inDegree.set(step.id, (inDegree.get(step.id) ?? 0) + 1)
            adjacency.get(dep.stepId)?.push(step.id)
        }
    }

    const queue = [...ids].filter((id) => inDegree.get(id) === 0)
    let visited = 0
    while (queue.length > 0) {
        const current = queue.shift()!
        visited++
        for (const next of adjacency.get(current) ?? []) {
            const remaining = (inDegree.get(next) ?? 0) - 1
            inDegree.set(next, remaining)
            if (remaining === 0) queue.push(next)
        }
    }

    if (visited !== steps.length) return "Cycle detected in workflow DAG."
    return null
}
