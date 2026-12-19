import { describe, expect, it } from "vite-plus/test";

import { barColor, isDarkAppearance } from "~/lib/theme";
import { toAppearance } from "~/state/appearance-store";

describe("appearance", () => {
  it("follows the system when set to system", () => {
    expect(isDarkAppearance("system", true)).toBe(true);
    expect(isDarkAppearance("system", false)).toBe(false);
  });

  it("ignores the system when set to light or dark", () => {
    expect(isDarkAppearance("light", true)).toBe(false);
    expect(isDarkAppearance("dark", false)).toBe(true);
  });

  it("falls back to system for a missing or unknown saved value", () => {
    expect(toAppearance(null)).toBe("system");
    expect(toAppearance("sepia")).toBe("system");
    expect(toAppearance("dark")).toBe("dark");
  });

  it("colors the phone's bars to match miko's appearance, not the system's", () => {
    expect(barColor(false)).toBe("#f7f7f5");
    expect(barColor(true)).toBe("#000000");
  });
});
