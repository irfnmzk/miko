import { describe, expect, it } from "vite-plus/test";

import { readFileSync } from "node:fs";

const styles = readFileSync(new URL("../../index.css", import.meta.url), "utf8");

const lightSurfaces = ["#f7f7f5", "#f2f2ef", "#ffffff", "#e2e2de"];
const darkSurfaces = ["#000000", "#111111", "#1c1b1a"];

function channel(value: number): number {
  const share = value / 255;
  return share <= 0.04045 ? share / 12.92 : ((share + 0.055) / 1.055) ** 2.4;
}

function luminance(hex: string): number {
  const [red, green, blue] = [1, 3, 5].map((start) =>
    channel(Number.parseInt(hex.slice(start, start + 2), 16)),
  );
  return 0.2126 * (red ?? 0) + 0.7152 * (green ?? 0) + 0.0722 * (blue ?? 0);
}

function contrast(first: string, second: string): number {
  const [lighter, darker] = [luminance(first), luminance(second)].toSorted((a, b) => b - a);
  return ((lighter ?? 0) + 0.05) / ((darker ?? 0) + 0.05);
}

function statusTokens(block: "light" | "dark"): Map<string, string> {
  const indent = block === "light" ? "\n  --status-" : "\n    --status-";
  const tokens = new Map<string, string>();
  for (const part of styles.split(indent).slice(1)) {
    const match = /^([a-z]+): (#[0-9a-f]{6});/.exec(part);
    if (match?.[1] !== undefined && match[2] !== undefined) tokens.set(match[1], match[2]);
  }
  return tokens;
}

const textTones = ["needs", "ready"];
const iconTones = ["needs", "ready", "working", "blocked", "done"];

describe.each([
  ["light", lightSurfaces],
  ["dark", darkSurfaces],
] as const)("%s status colours", (block, surfaces) => {
  const tokens = statusTokens(block);

  it("are all defined", () => {
    for (const tone of [...iconTones, "glyph"]) expect(tokens.get(tone)).toBeDefined();
  });

  it("stand out from every surface at least 3 to 1 as icons", () => {
    for (const tone of iconTones) {
      for (const surface of surfaces) {
        expect(contrast(tokens.get(tone) ?? "", surface)).toBeGreaterThanOrEqual(3);
      }
    }
  });

  it("are readable as text at least 4.5 to 1 where the state word uses them", () => {
    for (const tone of textTones) {
      for (const surface of surfaces) {
        expect(contrast(tokens.get(tone) ?? "", surface)).toBeGreaterThanOrEqual(4.5);
      }
    }
  });

  it("keep the badge symbol readable on every colour", () => {
    for (const tone of iconTones) {
      expect(contrast(tokens.get(tone) ?? "", tokens.get("glyph") ?? "")).toBeGreaterThanOrEqual(3);
    }
  });
});
