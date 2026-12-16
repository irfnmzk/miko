import { describe, expect, it } from "vite-plus/test";

import { drawQr } from "~/lib/qr-path";

describe("qr drawing", () => {
  it("draws a square code with a quiet margin around it", () => {
    const drawing = drawQr("https://miko.example.ts.net/pair#code=abc", 2);
    expect(drawing.size).toBeGreaterThanOrEqual(21 + 4);
    expect(drawing.path.startsWith("M2 2h7v1H2z")).toBe(true);
  });

  it("draws a different code for a different link", () => {
    expect(drawQr("https://a.example/pair#code=1", 0).path).not.toBe(
      drawQr("https://a.example/pair#code=2", 0).path,
    );
  });
});
