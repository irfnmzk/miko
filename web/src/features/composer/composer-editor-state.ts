import type { Editor, JSONContent } from "@tiptap/core";
import type { Node as ProseMirrorNode } from "@tiptap/pm/model";
import type { EditorState } from "@tiptap/pm/state";
import type { EditorView } from "@tiptap/pm/view";

import { type ComposerTrigger, detectComposerTrigger } from "~/features/composer/composer-trigger";

export interface ActiveTrigger extends ComposerTrigger {
  from: number;
  to: number;
}

function leafText(node: ProseMirrorNode): string {
  return node.type.name === "hardBreak" ? "\n" : "￼";
}

export function readActiveTrigger(state: EditorState): ActiveTrigger | null {
  const { $from, empty } = state.selection;
  if (!empty || !$from.parent.isTextblock || $from.parent.type.spec.code === true) return null;
  const text = $from.parent.textBetween(0, $from.parent.content.size, undefined, leafText);
  const trigger = detectComposerTrigger(text, $from.parentOffset);
  if (trigger === null) return null;
  const blockStart = $from.start();
  return { ...trigger, from: blockStart + trigger.rangeStart, to: blockStart + trigger.rangeEnd };
}

export function triggerAtPromptStart(state: EditorState, trigger: ActiveTrigger): boolean {
  return state.doc.textBetween(0, trigger.from, "\n", "￼").trim() === "";
}

export function insertMention(editor: Editor, trigger: ActiveTrigger, path: string): void {
  const nextCharacter = editor.state.doc.textBetween(
    trigger.to,
    Math.min(trigger.to + 1, editor.state.doc.content.size),
  );
  const to = nextCharacter === " " ? trigger.to + 1 : trigger.to;
  editor
    .chain()
    .focus()
    .insertContentAt({ from: trigger.from, to }, [
      { type: "composerMention", attrs: { path } },
      { type: "text", text: " " },
    ])
    .run();
}

export function insertBotMention(
  editor: Editor,
  trigger: ActiveTrigger,
  botId: string,
  name: string,
): void {
  const nextCharacter = editor.state.doc.textBetween(
    trigger.to,
    Math.min(trigger.to + 1, editor.state.doc.content.size),
  );
  const to = nextCharacter === " " ? trigger.to + 1 : trigger.to;
  editor
    .chain()
    .focus()
    .insertContentAt({ from: trigger.from, to }, [
      { type: "composerBotMention", attrs: { botId, name } },
      { type: "text", text: " " },
    ])
    .run();
}

function paragraphOf(line: string): JSONContent {
  if (line.length === 0) return { type: "paragraph" };
  return { type: "paragraph", content: [{ type: "text", text: line }] };
}

export function plainTextContent(text: string): JSONContent {
  return { type: "doc", content: text.split("\n").map(paragraphOf) };
}

export function caretOnEdge(view: EditorView, edge: "start" | "end"): boolean {
  const { selection } = view.state;
  if (!selection.empty) return false;
  const topIndex = selection.$from.index(0);
  const lastIndex = view.state.doc.childCount - 1;
  if (edge === "start" && topIndex !== 0) return false;
  if (edge === "end" && topIndex !== lastIndex) return false;
  return view.endOfTextblock(edge === "start" ? "up" : "down");
}
