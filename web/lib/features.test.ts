import { describe, expect, it } from "vitest"
import { FEATURE_NAMES, FEATURE_ORDER, featureName } from "./features"

describe("featureName", () => {
  it("returns the engine name for every known id", () => {
    for (const id of FEATURE_ORDER) {
      expect(featureName(id)).toBe(FEATURE_NAMES[id])
    }
  })

  it("falls back to the raw id for an unknown feature", () => {
    expect(featureName("F99")).toBe("F99")
  })

  it("lists ten features in id order", () => {
    expect(FEATURE_ORDER).toHaveLength(10)
    expect(FEATURE_ORDER[0]).toBe("F01")
    expect(FEATURE_ORDER[9]).toBe("F10")
  })
})
