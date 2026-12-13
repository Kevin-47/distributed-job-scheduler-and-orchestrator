export function formatWorkflowInterval(interval: number) {
    if (interval === 1440) return "daily"

    const isHourly = interval % 60 === 0 && interval >= 60
    const amount = isHourly ? interval / 60 : interval
    const unit = isHourly ? "hour" : "minute"

    return `every ${amount} ${unit}${amount !== 1 ? "s" : ""}`
}

const CRON_PRESET_LABELS: Record<string, string> = {
    "@yearly": "yearly",
    "@annually": "yearly",
    "@monthly": "monthly",
    "@weekly": "weekly",
    "@daily": "daily",
    "@midnight": "daily",
    "@hourly": "hourly",
}

const CRON_FIELD_BOUNDS: ReadonlyArray<readonly [number, number]> = [
    [0, 59],
    [0, 23],
    [1, 31],
    [1, 12],
    [0, 7],
]

function isValidCronPart(part: string, min: number, max: number): boolean {
    if (!part) return false

    const slashSegments = part.split("/")
    if (slashSegments.length > 2) return false

    const [rangeExpr, stepExpr] = slashSegments
    if (stepExpr !== undefined) {
        if (!/^\d+$/.test(stepExpr)) return false
        const step = Number(stepExpr)
        if (step <= 0) return false
    }

    if (rangeExpr === "*") return true

    const dashSegments = rangeExpr.split("-")
    if (dashSegments.length > 2) return false

    if (dashSegments.length === 2) {
        const [startRaw, endRaw] = dashSegments
        if (!/^\d+$/.test(startRaw) || !/^\d+$/.test(endRaw)) return false
        const start = Number(startRaw)
        const end = Number(endRaw)
        return start >= min && end <= max && start <= end
    }

    if (!/^\d+$/.test(rangeExpr)) return false
    const value = Number(rangeExpr)
    return value >= min && value <= max
}

export function isValidCronExpression(expr: string): boolean {
    const trimmed = expr.trim()
    if (!trimmed) return false

    if (trimmed.startsWith("@")) {
        if (trimmed in CRON_PRESET_LABELS) return true
        if (trimmed.startsWith("@every ")) {
            const duration = trimmed.slice("@every ".length).trim()
            return /^\d+[mh]$/.test(duration) && Number(duration.slice(0, -1)) > 0
        }
        return false
    }

    const fields = trimmed.split(/\s+/)
    if (fields.length !== 5) return false

    return fields.every((field, index) => {
        const [min, max] = CRON_FIELD_BOUNDS[index]
        return field.split(",").every((part) => isValidCronPart(part, min, max))
    })
}

export function isValidTimeZone(timeZone: string): boolean {
    const trimmed = timeZone.trim()
    if (!trimmed) return false
    try {
        new Intl.DateTimeFormat("en-US", { timeZone: trimmed })
        return true
    } catch {
        return false
    }
}

export function formatCronSchedule(expr: string, timeZone = "UTC"): string {
    const trimmed = expr.trim()
    const preset = CRON_PRESET_LABELS[trimmed]
    if (preset) return `${preset} (${timeZone})`
    return `${trimmed} (${timeZone})`
}
