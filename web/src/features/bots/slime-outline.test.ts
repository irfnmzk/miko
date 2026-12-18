import { describe, expect, it } from "vite-plus/test";

import { slimeShapes } from "~/features/bots/slime-shapes";
import { slimeFace, slimeFrames } from "~/features/bots/slime-outline";

function numbersIn(path: string): number[] {
  return [...path.matchAll(/-?\d+(?:\.\d+)?/g)].map((match) => Number(match[0]));
}

describe("slime outlines", () => {
  it("give every shape five closed frames with the same number of points, so they morph", () => {
    for (const shape of slimeShapes) {
      const frames = slimeFrames(shape);
      expect(frames).toHaveLength(5);
      const counts = new Set(frames.map((frame) => numbersIn(frame).length));
      expect(counts.size).toBe(1);
      for (const frame of frames) expect(frame.endsWith("Z")).toBe(true);
    }
  });

  it("keep every body inside the tile and on its floor", () => {
    for (const shape of slimeShapes) {
      for (const frame of slimeFrames(shape)) {
        for (const value of numbersIn(frame)) {
          expect(value).toBeGreaterThan(4);
          expect(value).toBeLessThan(96);
        }
      }
    }
  });

  it("place the face inside the body, eyes above the mouth", () => {
    for (const shape of slimeShapes) {
      const face = slimeFace(shape);
      expect(face.topY).toBeLessThan(face.eyesY);
      expect(face.eyesY).toBeLessThan(face.mouthY);
      expect(face.mouthY).toBeLessThan(87);
    }
  });
});
