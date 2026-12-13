import { describe, expect, it } from "vite-plus/test";

import {
  mascotColorNames,
  mascotEyes,
  mascotMouths,
  mascotShapes,
  randomMascot,
  toMascot,
} from "~/features/bots/mascot-parts";

describe("randomMascot", () => {
  it("picks every part from its list", () => {
    for (const value of [0, 0.5, 0.9999]) {
      const mascot = randomMascot(() => value);
      expect(mascotShapes).toContain(mascot.shape);
      expect(mascotEyes).toContain(mascot.eyes);
      expect(mascotMouths).toContain(mascot.mouth);
      expect(mascotColorNames).toContain(mascot.color);
    }
  });

  it("reaches the first and last choices", () => {
    expect(randomMascot(() => 0).shape).toBe("circle");
    expect(randomMascot(() => 0.9999).shape).toBe("octagon");
  });
});

describe("toMascot", () => {
  it("keeps known parts", () => {
    expect(toMascot({ shape: "hex", eyes: "specs", mouth: "cat", color: "lime" })).toEqual({
      shape: "hex",
      eyes: "specs",
      mouth: "cat",
      color: "lime",
    });
  });

  it("falls back for unknown parts", () => {
    expect(toMascot({ shape: "cloud", eyes: "angry", mouth: "tongue", color: "plaid" })).toEqual({
      shape: "squircle",
      eyes: "dot",
      mouth: "smile",
      color: "blue",
    });
  });
});
