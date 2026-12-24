import { describe, expect, it } from "vite-plus/test";

import { keepInlineCodeTogether } from "@/chat/inline-code";

const joiner = "\u2060";

describe("keepInlineCodeTogether", () => {
  it("stops a line break after a slash or dash inside inline code", () => {
    expect(keepInlineCodeTogether("try `r/AnimeWallpaper` and `low-res`")).toBe(
      `try \`r/${joiner}AnimeWallpaper\` and \`low-${joiner}res\``,
    );
  });

  it("leaves plain text and fenced code alone", () => {
    const text = "a/b\n```\nls r/x\n```\nend";
    expect(keepInlineCodeTogether(text)).toBe(text);
  });
});
