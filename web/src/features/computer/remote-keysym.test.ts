import { describe, expect, it } from "vite-plus/test";

import {
  keysymForCharacter,
  keysymForNamedKey,
  keysymsForText,
} from "~/features/computer/remote-keysym";

describe("remote keysyms", () => {
  it("uses the character code for plain letters, digits and Latin-1", () => {
    expect(keysymForCharacter("a")).toBe(0x61);
    expect(keysymForCharacter("7")).toBe(0x37);
    expect(keysymForCharacter("é")).toBe(0xe9);
  });

  it("uses X11 unicode keysyms beyond Latin-1", () => {
    expect(keysymForCharacter("€")).toBe(0x010020ac);
    expect(keysymForCharacter("😀")).toBe(0x0101f600);
  });

  it("sends nothing for control characters", () => {
    expect(keysymForCharacter("\u0007")).toBeNull();
  });

  it("knows the keys a phone keyboard sends by name", () => {
    expect(keysymForNamedKey("Enter")).toBe(0xff0d);
    expect(keysymForNamedKey("Backspace")).toBe(0xff08);
    expect(keysymForNamedKey("Shift")).toBeNull();
  });

  it("turns typed text into keysyms, new lines into Enter", () => {
    expect(keysymsForText("hi\n")).toEqual([0x68, 0x69, 0xff0d]);
  });
});
