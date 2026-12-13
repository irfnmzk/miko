import { describe, expect, it } from "vite-plus/test";

import { maxImageBytes, takeComposerImages } from "~/features/composer/composer-images";

function file(name: string, type: string, size = 100) {
  return { name, type, size };
}

describe("takeComposerImages", () => {
  it("accepts supported images", () => {
    const images = [file("a.png", "image/png"), file("b.jpg", "image/jpeg")];
    expect(takeComposerImages(images, 0)).toEqual({ accepted: images, error: null });
  });

  it("rejects files that are not images", () => {
    const result = takeComposerImages([file("notes.txt", "text/plain")], 0);
    expect(result.accepted).toEqual([]);
    expect(result.error).toBe("'notes.txt' is not an image. Only images can be attached.");
  });

  it("rejects an image over 10 MB and keeps the rest", () => {
    const small = file("small.png", "image/png");
    const result = takeComposerImages([file("big.png", "image/png", maxImageBytes + 1), small], 0);
    expect(result.accepted).toEqual([small]);
    expect(result.error).toBe("'big.png' is too large to attach. Images can be up to 10 MB.");
  });

  it("stops at ten images per message", () => {
    const result = takeComposerImages([file("a.png", "image/png"), file("b.png", "image/png")], 9);
    expect(result.accepted).toHaveLength(1);
    expect(result.error).toBe("You can attach up to 10 images per message.");
  });
});
