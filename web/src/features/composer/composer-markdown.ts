import type { JSONContent } from "@tiptap/core";

import { serializeComposerFileLink } from "~/features/composer/composer-file-link";

type WrappingMark = "bold" | "italic" | "strike";

const wrappingMarks: readonly WrappingMark[] = ["bold", "italic", "strike"];

const markDelimiters: Record<WrappingMark, string> = {
  bold: "**",
  italic: "*",
  strike: "~~",
};

const blocksFollowedByBlankLine = new Set(["bulletList", "orderedList", "taskList", "blockquote"]);

function markNames(node: JSONContent): Set<string> {
  return new Set((node.marks ?? []).map((mark) => mark.type));
}

function longestRun(text: string, character: string): number {
  let longest = 0;
  let current = 0;
  for (const next of text) {
    current = next === character ? current + 1 : 0;
    longest = Math.max(longest, current);
  }
  return longest;
}

function inlineCode(text: string): string {
  const fence = "`".repeat(longestRun(text, "`") + 1);
  const padding = text.startsWith("`") || text.endsWith("`") ? " " : "";
  return `${fence}${padding}${text}${padding}${fence}`;
}

function inlineAtom(node: JSONContent): string {
  if (node.type === "hardBreak") return "\n";
  if (node.type === "composerMention")
    return serializeComposerFileLink(String(node.attrs?.path ?? ""));
  if (node.type === "composerBotMention") return `@${String(node.attrs?.name ?? "")}`;
  return "";
}

function serializeInline(nodes: readonly JSONContent[] = []): string {
  let output = "";
  const open: WrappingMark[] = [];
  const closeUntil = (keep: Set<string>) => {
    while (open.length > 0 && !open.every((mark) => keep.has(mark))) {
      const mark = open.pop();
      if (mark) output += markDelimiters[mark];
    }
  };
  for (const node of nodes) {
    const marks = node.type === "text" ? markNames(node) : new Set<string>();
    closeUntil(marks);
    for (const mark of wrappingMarks) {
      if (!marks.has(mark) || open.includes(mark)) continue;
      open.push(mark);
      output += markDelimiters[mark];
    }
    if (node.type !== "text") output += inlineAtom(node);
    else output += marks.has("code") ? inlineCode(node.text ?? "") : (node.text ?? "");
  }
  closeUntil(new Set());
  return output;
}

function indentContinuation(text: string, indent: string): string {
  return text.replaceAll("\n", `\n${indent}`);
}

function serializeListItem(item: JSONContent, marker: string): string {
  const indent = " ".repeat(marker.length);
  const lines = serializeBlocks(item.content ?? [], "\n");
  return `${marker}${indentContinuation(lines, indent)}`;
}

function serializeList(list: JSONContent): string {
  const start = Number(list.attrs?.start ?? 1);
  return (list.content ?? [])
    .map((item, index) => {
      if (list.type === "orderedList") return serializeListItem(item, `${start + index}. `);
      if (list.type === "taskList") {
        return serializeListItem(item, item.attrs?.checked ? "- [x] " : "- [ ] ");
      }
      return serializeListItem(item, "- ");
    })
    .join("\n");
}

function serializeCodeBlock(block: JSONContent): string {
  const text = (block.content ?? []).map((node) => node.text ?? "").join("");
  const fence = "`".repeat(Math.max(3, longestRun(text, "`") + 1));
  const language = typeof block.attrs?.language === "string" ? block.attrs.language : "";
  return `${fence}${language}\n${text}${text.length > 0 ? "\n" : ""}${fence}`;
}

function serializeBlock(block: JSONContent): string {
  switch (block.type) {
    case "paragraph":
      return serializeInline(block.content);
    case "heading":
      return `${"#".repeat(Number(block.attrs?.level ?? 1))} ${serializeInline(block.content)}`;
    case "codeBlock":
      return serializeCodeBlock(block);
    case "horizontalRule":
      return "---";
    case "blockquote":
      return `> ${indentContinuation(serializeBlocks(block.content ?? [], "\n"), "> ")}`;
    case "bulletList":
    case "orderedList":
    case "taskList":
      return serializeList(block);
    default:
      return serializeInline(block.content);
  }
}

function serializeBlocks(blocks: readonly JSONContent[], separator: string): string {
  let output = "";
  blocks.forEach((block, index) => {
    const previous = blocks[index - 1];
    if (previous) {
      const needsBlankLine =
        blocksFollowedByBlankLine.has(previous.type ?? "") && block.type === "paragraph";
      output += needsBlankLine ? `${separator}${separator}` : separator;
    }
    output += serializeBlock(block);
  });
  return output;
}

export function serializeComposerDoc(doc: JSONContent): string {
  return serializeBlocks(doc.content ?? [], "\n");
}
