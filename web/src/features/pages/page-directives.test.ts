import { describe, expect, it } from "vite-plus/test";

import {
  maxPagesPerMessage,
  pageDirectives,
  splitPageDirectives,
} from "~/features/pages/page-directives";

describe("splitPageDirectives", () => {
  it("keeps text without directives as one markdown part", () => {
    expect(splitPageDirectives("Hello **there**")).toEqual([
      { kind: "markdown", line: 0, text: "Hello **there**" },
    ]);
    expect(splitPageDirectives("")).toEqual([]);
  });

  it("splits a whole directive line out of the text", () => {
    const text = 'Here it is:\n::miko-page{file="report.html" title="Weekly report"}\nDone.';
    expect(splitPageDirectives(text)).toEqual([
      { kind: "markdown", line: 0, text: "Here it is:" },
      { kind: "page", line: 1, page: { file: "report.html", title: "Weekly report" } },
      { kind: "markdown", line: 2, text: "Done." },
    ]);
  });

  it("reads a directive without a title and with trailing spaces", () => {
    expect(splitPageDirectives('::miko-page{file="chart.svg"}  \r')).toEqual([
      { kind: "page", line: 0, page: { file: "chart.svg", title: null } },
    ]);
  });

  it("ignores directives that are not the whole line", () => {
    const text = 'See ::miko-page{file="a.html"} here\n  ::miko-page{file="b.html"}';
    expect(pageDirectives(text)).toEqual([]);
  });

  it("leaves directives inside code fences as text", () => {
    const text = [
      "```md",
      '::miko-page{file="inside.html"}',
      "```",
      '::miko-page{file="outside.html"}',
      "~~~~",
      "```",
      '::miko-page{file="tilde.html"}',
      "~~~~",
    ].join("\n");
    expect(pageDirectives(text).map((page) => page.file)).toEqual(["outside.html"]);
  });

  it("treats an unclosed fence as code until the end", () => {
    expect(pageDirectives('```\n::miko-page{file="late.html"}')).toEqual([]);
  });

  it("keeps directives past the limit as plain text", () => {
    const lines = Array.from(
      { length: maxPagesPerMessage + 2 },
      (_, index) => `::miko-page{file="p${index}.html"}`,
    );
    const parts = splitPageDirectives(lines.join("\n"));
    expect(parts.filter((part) => part.kind === "page")).toHaveLength(maxPagesPerMessage);
    expect(parts.at(-1)).toEqual({
      kind: "markdown",
      line: maxPagesPerMessage,
      text: '::miko-page{file="p8.html"}\n::miko-page{file="p9.html"}',
    });
  });
});
