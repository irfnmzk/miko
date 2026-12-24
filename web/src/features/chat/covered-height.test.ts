import { describe, expect, it } from "vite-plus/test";

import { coveredHeight } from "~/features/chat/covered-height";

describe("coveredHeight", () => {
  it("does not reserve space for the composer in the document flow", () => {
    expect(coveredHeight({ top: 600 }, [])).toBe(0);
  });

  it("reserves space for a drawer that extends above the composer", () => {
    expect(coveredHeight({ top: 600 }, [560])).toBe(40);
  });

  it("ignores a drawer that sits inside the composer's own bounds", () => {
    expect(coveredHeight({ top: 600 }, [620])).toBe(0);
  });
});
