import type { ContentMatch, NodeType } from "@tiptap/pm/model";
import { type EditorState, Selection, TextSelection, type Transaction } from "@tiptap/pm/state";
import type { EditorView } from "@tiptap/pm/view";

type Dispatch = (transaction: Transaction) => void;

const codeBlockIndent = "  ";
const openingFencePattern = /^(`{3,}|~{3,})([^`\s]*)\s*$/;

function leadingWhitespace(line: string): string {
  return /^[ \t]*/.exec(line)?.[0] ?? "";
}

function outdentLine(line: string): string {
  if (line.startsWith(codeBlockIndent)) return line.slice(codeBlockIndent.length);
  if (line.startsWith("\t") || line.startsWith(" ")) return line.slice(1);
  return line;
}

function indentLine(line: string, direction: "in" | "out"): string {
  if (direction === "out") return outdentLine(line);
  return /^\r?$/.test(line) ? line : `${codeBlockIndent}${line}`;
}

export function selectionInOneCodeBlock(state: EditorState): boolean {
  const { $from, $to } = state.selection;
  return $from.parent.type.spec.code === true && $from.sameParent($to);
}

function codeBlockRange(state: EditorState) {
  if (!selectionInOneCodeBlock(state)) return null;
  const { $from } = state.selection;
  const from = $from.start();
  return { from, to: from + $from.parent.content.size, text: $from.parent.textContent };
}

export function indentedNewlineInCodeBlock(state: EditorState, dispatch: Dispatch): boolean {
  const block = codeBlockRange(state);
  if (!block) return false;
  const { from, to } = state.selection;
  const beforeCursor = block.text.slice(0, from - block.from);
  const indent = leadingWhitespace(beforeCursor.slice(beforeCursor.lastIndexOf("\n") + 1));
  if (indent.length === 0) return false;
  const inserted = `\n${indent}`;
  const transaction = state.tr.insertText(inserted, from, to);
  transaction.setSelection(TextSelection.create(transaction.doc, from + inserted.length));
  dispatch(transaction.scrollIntoView());
  return true;
}

function defaultBlockAt(match: ContentMatch): NodeType | null {
  for (let index = 0; index < match.edgeCount; index += 1) {
    const { type } = match.edge(index);
    if (type.isTextblock && !type.hasRequiredAttrs()) return type;
  }
  return null;
}

export function exitCodeBlockOnTrailingBlankLines(view: EditorView): boolean {
  const { $from, empty } = view.state.selection;
  if (!empty || $from.parent.type.spec.code !== true) return false;
  if ($from.parentOffset !== $from.parent.content.size) return false;
  const trailing = /(\r?\n[ \t]*\r?\n[ \t]*)\r?$/.exec($from.parent.textContent);
  const blankLines = trailing?.[1];
  if (!trailing || blankLines === undefined) return false;
  const above = $from.node(-1);
  const after = $from.indexAfter(-1);
  const exitType = defaultBlockAt(above.contentMatchAt(after));
  const exitBlock = exitType?.createAndFill();
  if (!exitType || !exitBlock || !above.canReplaceWith(after, after, exitType)) return false;

  const blankStart = $from.pos - trailing[0].length;
  const transaction = view.state.tr.delete(blankStart, blankStart + blankLines.length);
  const exitPosition = transaction.mapping.map($from.after());
  transaction.replaceWith(exitPosition, exitPosition, exitBlock);
  transaction.setSelection(Selection.near(transaction.doc.resolve(exitPosition), 1));
  view.dispatch(transaction.scrollIntoView());
  return true;
}

export function indentCodeBlock(
  state: EditorState,
  direction: "in" | "out",
  dispatch: Dispatch,
): boolean {
  const block = codeBlockRange(state);
  if (!block) return false;
  const { from, to } = state.selection;
  if (from === to && direction === "in") {
    dispatch(state.tr.insertText(codeBlockIndent, from, to).scrollIntoView());
    return true;
  }
  const startOffset = from - block.from;
  const endOffset = to - block.from;
  const lineStart = startOffset === 0 ? 0 : block.text.lastIndexOf("\n", startOffset - 1) + 1;
  const newlineAfter = block.text.indexOf("\n", Math.max(startOffset, endOffset - 1));
  const lineEnd = newlineAfter === -1 ? block.text.length : newlineAfter;
  const lines = block.text.slice(lineStart, lineEnd).split("\n");

  const transaction = state.tr;
  let position = block.from + lineStart;
  for (const line of lines) {
    const delta = indentLine(line, direction).length - line.length;
    const start = transaction.mapping.map(position);
    if (delta > 0) transaction.insertText(codeBlockIndent, start);
    if (delta < 0) transaction.delete(start, start - delta);
    position += line.length + 1;
  }
  if (!transaction.docChanged) return true;
  transaction.setSelection(state.selection.map(transaction.doc, transaction.mapping));
  dispatch(transaction.scrollIntoView());
  return true;
}

export function convertCodeFenceOnEnter(state: EditorState, dispatch: Dispatch): boolean {
  const { $from, empty } = state.selection;
  if (!empty || $from.parent.type.name !== "paragraph" || $from.depth !== 1) return false;
  if ($from.parentOffset !== $from.parent.content.size) return false;
  const opening = openingFencePattern.exec($from.parent.textContent);
  const codeBlock = state.schema.nodes.codeBlock;
  if (!opening || !codeBlock) return false;

  const blockStart = $from.before();
  const transaction = state.tr.replaceWith(
    blockStart,
    blockStart + $from.parent.nodeSize,
    codeBlock.create({ language: opening[2] || null }),
  );
  transaction.setSelection(TextSelection.create(transaction.doc, blockStart + 1));
  dispatch(transaction.scrollIntoView());
  return true;
}
