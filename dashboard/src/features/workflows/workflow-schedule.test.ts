import { describe, expect, it } from "vitest"

import {
    formatCronSchedule,
    formatWorkflowInterval,
    isValidCronExpression,
    isValidTimeZone,
} from "./workflow-schedule"

describe("workflow schedule helpers", () => {
    it("formats minute and hour intervals", () => {
        expect(formatWorkflowInterval(1)).toBe("every 1 minute")
        expect(formatWorkflowInterval(15)).toBe("every 15 minutes")
        expect(formatWorkflowInterval(60)).toBe("every 1 hour")
        expect(formatWorkflowInterval(1440)).toBe("daily")
    })

    it("validates standard 5-field cron expressions and presets", () => {
        expect(isValidCronExpression("*/15 * * * *")).toBe(true)
        expect(isValidCronExpression("0,30 9-17 * * 1-5")).toBe(true)
        expect(isValidCronExpression("@daily")).toBe(true)
        expect(isValidCronExpression("@every 5m")).toBe(true)

        expect(isValidCronExpression("")).toBe(false)
        expect(isValidCronExpression("* * * *")).toBe(false)
        expect(isValidCronExpression("60 * * * *")).toBe(false)
        expect(isValidCronExpression("10-5 * * * *")).toBe(false)
        expect(isValidCronExpression("@every 0m")).toBe(false)
        expect(isValidCronExpression("@quarterly")).toBe(false)
    })

    it("validates IANA timezones and formats cron labels", () => {
        expect(isValidTimeZone("UTC")).toBe(true)
        expect(isValidTimeZone("Asia/Kolkata")).toBe(true)
        expect(isValidTimeZone("Invalid/Zone")).toBe(false)
        expect(formatCronSchedule("@daily", "America/New_York")).toBe("daily (America/New_York)")
        expect(formatCronSchedule("*/5 * * * *", "UTC")).toBe("*/5 * * * * (UTC)")
    })
})
