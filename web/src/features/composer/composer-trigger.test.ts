import { describe, expect, it } from "vite-plus/test";

import { detectComposerTrigger } from "~/features/composer/composer-trigger";

describe("detectComposerTrigger", () => {
  it("finds a file mention being typed", () => {
    expect(detectComposerTrigger("look at @src/ma", 15)).toEqual({
      kind: "path",
      query: "src/ma",
      rangeStart: 8,
      rangeEnd: 15,
    });
  });

  it("finds a slash command at the start of a word", () => {
    expect(detectComposerTrigger("/comp", 5)).toEqual({
      kind: "slash-command",
      query: "comp",
      rangeStart: 0,
      rangeEnd: 5,
    });
  });

  it("reads a word with a second slash as a path, not a command", () => {
    expect(detectComposerTrigger("/usr/bin", 4)).toBeNull();
  });

  it("ignores an email address and a mention that already names lines", () => {
    expect(detectComposerTrigger("mail me@example.com", 19)).toBeNull();
    expect(detectComposerTrigger("@table.tsx:266-271", 18)).toBeNull();
  });

  it("stops at whitespace before the cursor", () => {
    expect(detectComposerTrigger("@src done", 9)).toBeNull();
  });
});
