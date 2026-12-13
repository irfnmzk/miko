import { describe, expect, it } from "vite-plus/test";

import {
  codeBlockLanguages,
  codeLanguageLabel,
  filterCodeLanguages,
} from "~/features/composer/code-languages";

describe("filterCodeLanguages", () => {
  it("ranks the language an alias names first when filtering the picker", () => {
    const firstIds = ["ts", "yml", "TXT"].map(
      (query) => filterCodeLanguages(codeBlockLanguages, query)[0]?.id,
    );
    expect(firstIds).toEqual(["typescript", "yaml", ""]);
  });

  it("names an unknown language by its id", () => {
    expect(codeLanguageLabel("py")).toBe("Python");
    expect(codeLanguageLabel("cobol")).toBe("cobol");
  });
});
