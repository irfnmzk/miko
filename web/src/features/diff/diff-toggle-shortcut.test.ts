import { describe, expect, it } from "vite-plus/test";

import {
  diffToggleShortcutLabel,
  isDiffToggleShortcut,
} from "~/features/diff/diff-toggle-shortcut";
import { platformIsMac } from "~/lib/mod-shortcut";

const noModifiers = { metaKey: false, ctrlKey: false, shiftKey: false, altKey: false };

describe("isDiffToggleShortcut", () => {
  it("matches Ctrl+D outside macOS", () => {
    expect(isDiffToggleShortcut({ ...noModifiers, key: "d", ctrlKey: true }, false)).toBe(true);
  });

  it("matches Command+D on macOS", () => {
    expect(isDiffToggleShortcut({ ...noModifiers, key: "d", metaKey: true }, true)).toBe(true);
  });

  it("ignores Ctrl+D on macOS, where it deletes forward in text", () => {
    expect(isDiffToggleShortcut({ ...noModifiers, key: "d", ctrlKey: true }, true)).toBe(false);
  });

  it("ignores D without the modifier or with Shift", () => {
    expect(isDiffToggleShortcut({ ...noModifiers, key: "d" }, false)).toBe(false);
    expect(
      isDiffToggleShortcut({ ...noModifiers, key: "D", ctrlKey: true, shiftKey: true }, false),
    ).toBe(false);
  });
});

describe("platformIsMac", () => {
  it("recognises macOS platform names", () => {
    expect(platformIsMac("MacIntel")).toBe(true);
    expect(platformIsMac("Linux x86_64")).toBe(false);
  });
});

describe("diffToggleShortcutLabel", () => {
  it("names the shortcut for the platform", () => {
    expect(diffToggleShortcutLabel(true)).toBe("⌘D");
    expect(diffToggleShortcutLabel(false)).toBe("Ctrl+D");
  });
});
