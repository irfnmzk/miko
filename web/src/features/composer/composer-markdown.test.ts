import type { JSONContent } from "@tiptap/core";
import { describe, expect, it } from "vite-plus/test";

import { serializeComposerDoc } from "~/features/composer/composer-markdown";

function text(value: string, ...marks: string[]): JSONContent {
  return { type: "text", text: value, marks: marks.map((type) => ({ type })) };
}

function paragraph(...content: JSONContent[]): JSONContent {
  return { type: "paragraph", content };
}

function doc(...content: JSONContent[]): JSONContent {
  return { type: "doc", content };
}

function item(...content: JSONContent[]): JSONContent {
  return { type: "listItem", content };
}

describe("serializeComposerDoc", () => {
  it("writes each paragraph on its own line", () => {
    expect(
      serializeComposerDoc(doc(paragraph(text("one")), paragraph(), paragraph(text("two")))),
    ).toBe("one\n\ntwo");
  });

  it("writes bold, italic, strike and inline code as markdown", () => {
    const value = doc(
      paragraph(
        text("make "),
        text("this", "bold"),
        text(" and that", "bold", "italic"),
        text(" "),
        text("gone", "strike"),
        text(" run "),
        text("make `x`", "code"),
      ),
    );
    expect(serializeComposerDoc(value)).toBe(
      "make **this* and that*** ~~gone~~ run `` make `x` ``",
    );
  });

  it("writes a fenced code block with its language", () => {
    const block = {
      type: "codeBlock",
      attrs: { language: "ts" },
      content: [{ type: "text", text: "const a = 1;" }],
    };
    expect(serializeComposerDoc(doc(paragraph(text("before")), block))).toBe(
      "before\n```ts\nconst a = 1;\n```",
    );
  });

  it("lengthens the fence around code that holds a fence", () => {
    const block = { type: "codeBlock", content: [{ type: "text", text: "```\ninside\n```" }] };
    expect(serializeComposerDoc(doc(block))).toBe("````\n```\ninside\n```\n````");
  });

  it("writes bullet, numbered and task lists, nesting by the marker width", () => {
    const bullets = {
      type: "bulletList",
      content: [
        item(paragraph(text("a")), {
          type: "orderedList",
          attrs: { start: 1 },
          content: [item(paragraph(text("one"))), item(paragraph(text("two")))],
        }),
        item(paragraph(text("b"))),
      ],
    };
    const tasks = {
      type: "taskList",
      content: [
        { type: "taskItem", attrs: { checked: true }, content: [paragraph(text("done"))] },
        { type: "taskItem", attrs: { checked: false }, content: [paragraph(text("todo"))] },
      ],
    };
    expect(serializeComposerDoc(doc(bullets, tasks, paragraph(text("after"))))).toBe(
      "- a\n  1. one\n  2. two\n- b\n- [x] done\n- [ ] todo\n\nafter",
    );
  });

  it("serializes a file mention as a markdown link to the session-relative path", () => {
    const mention = { type: "composerMention", attrs: { path: "web/src/main.tsx" } };
    expect(serializeComposerDoc(doc(paragraph(text("see "), mention, text(" please"))))).toBe(
      "see [main.tsx](web/src/main.tsx) please",
    );
  });
});
