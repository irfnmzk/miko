import { describe, expect, it } from "vite-plus/test";

import { botInitials, botPictureColor, botPictureShape } from "~/features/bots/bot-picture-options";

describe("botInitials", () => {
  it("uses the first letter of a one-word name", () => {
    expect(botInitials("scout")).toBe("S");
  });

  it("uses the first letters of the first two words", () => {
    expect(botInitials("release notes writer")).toBe("RN");
  });

  it("falls back to a question mark when the name has no letters", () => {
    expect(botInitials("  !! ")).toBe("?");
  });
});

describe("botPictureShape", () => {
  it("falls back to a circle for an unknown shape", () => {
    expect(botPictureShape("triangle")).toBe("circle");
    expect(botPictureShape("hexagon")).toBe("hexagon");
  });
});

describe("botPictureColor", () => {
  it("keeps a known color and derives one from the name otherwise", () => {
    expect(botPictureColor({ name: "Scout", pictureColor: "teal" })).toBe("teal");
    expect(botPictureColor({ name: "Scout", pictureColor: "" })).toBe(
      botPictureColor({ name: "Scout", pictureColor: "plaid" }),
    );
  });
});
