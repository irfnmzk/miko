import { describe, expect, it } from "vite-plus/test";

import { formatBytes, formatMegabytes } from "~/lib/byte-size";

describe("byte size", () => {
  it("says zero bytes for an empty size", () => {
    expect(formatBytes(0)).toBe("0 bytes");
  });

  it("rounds small sizes up to whole kilobytes", () => {
    expect(formatBytes(500)).toBe("1 KB");
    expect(formatBytes(300 * 1024)).toBe("300 KB");
  });

  it("shows megabytes and gigabytes with at most one decimal", () => {
    expect(formatBytes(412 * 1024 * 1024)).toBe("412 MB");
    expect(formatBytes(1.25 * 1024 * 1024)).toBe("1.3 MB");
    expect(formatBytes(1.2 * 1024 * 1024 * 1024)).toBe("1.2 GB");
  });

  it("shows a limit in megabytes the same way", () => {
    expect(formatMegabytes(5120)).toBe("5 GB");
  });
});
