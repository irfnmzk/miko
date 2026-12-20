import { describe, expect, it } from "vite-plus/test";

import { coveredHeight } from "~/features/chat/covered-height";

describe("coveredHeight", () => {
  it("is the composer's own height when nothing reserves space above it", () => {
    expect(coveredHeight({ top: 600, bottom: 760 }, [])).toBe(160);
  });

  it("reaches up to the top of a drawer that sits above the composer", () => {
    expect(coveredHeight({ top: 600, bottom: 760 }, [560])).toBe(200);
  });

  it("ignores a drawer that sits inside the composer's own bounds", () => {
    expect(coveredHeight({ top: 600, bottom: 760 }, [620])).toBe(160);
  });
});
