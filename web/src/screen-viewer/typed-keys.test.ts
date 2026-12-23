import { describe, expect, it } from "vite-plus/test";

import { keysymOf, typedChange } from "~/screen-viewer/typed-keys";

describe("typed keys", () => {
  it("sends plain letters and Latin-1 as their own code", () => {
    expect(keysymOf("a")).toBe(0x61);
    expect(keysymOf("Z")).toBe(0x5a);
    expect(keysymOf("é")).toBe(0xe9);
  });

  it("sends Enter and Tab as their X keys", () => {
    expect(keysymOf("\n")).toBe(0xff0d);
    expect(keysymOf("\t")).toBe(0xff09);
  });

  it("sends other characters as Unicode keys", () => {
    expect(keysymOf("€")).toBe(0x010020ac);
  });

  it("reads typed text added after what was there", () => {
    expect(typedChange(" ", " hi")).toEqual({ deletions: 0, text: "hi" });
  });

  it("reads a backspace as one deletion", () => {
    expect(typedChange(" ", "")).toEqual({ deletions: 1, text: "" });
  });

  it("replaces everything when the keyboard rewrote the text", () => {
    expect(typedChange("ab", "cd")).toEqual({ deletions: 2, text: "cd" });
  });
});
