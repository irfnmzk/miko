import { describe, expect, it } from "vite-plus/test";

import { logoInitial, logoMaskStyle } from "~/components/icons/model-logo-style";

describe("model logo", () => {
  it("masks the provider's logo file", () => {
    expect(logoMaskStyle("deepseek").maskImage).toBe("url(/logos/deepseek.svg)");
  });

  it("falls back to the first letter of the name", () => {
    expect(logoInitial("~google")).toBe("G");
    expect(logoInitial("")).toBe("?");
  });
});
