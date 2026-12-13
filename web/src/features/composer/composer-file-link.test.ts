import { describe, expect, it } from "vite-plus/test";

import { serializeComposerFileLink } from "~/features/composer/composer-file-link";

describe("serializeComposerFileLink", () => {
  it("encodes markdown-sensitive destination characters", () => {
    expect(serializeComposerFileLink("docs/My File (draft).md")).toBe(
      "[My File (draft).md](docs/My%20File%20%28draft%29.md)",
    );
  });

  it("supports windows paths", () => {
    expect(serializeComposerFileLink("C:\\repo\\src\\index.ts")).toBe(
      "[index.ts](C:%5Crepo%5Csrc%5Cindex.ts)",
    );
  });

  it("escapes emphasis characters in the label", () => {
    expect(serializeComposerFileLink("pkg/__init__.py")).toBe(
      "[\\_\\_init\\_\\_.py](pkg/__init__.py)",
    );
  });

  it("marks a bare name that could read as a word or a link scheme as relative", () => {
    expect(serializeComposerFileLink("notes")).toBe("[notes](./notes)");
    expect(serializeComposerFileLink("c:notes.md")).toBe("[c:notes.md](./c:notes.md)");
    expect(serializeComposerFileLink("Makefile")).toBe("[Makefile](Makefile)");
    expect(serializeComposerFileLink("README.md")).toBe("[README.md](README.md)");
  });
});
