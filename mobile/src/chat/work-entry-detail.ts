import type { Item } from "~/api/types";
import { ItemThought } from "~/api/types";
import { toolCallInputDetail } from "~/features/chat/tool-call-detail";

const outputLineLimit = 40;

export interface WorkEntryDetail {
  command: string;
  input: string;
  paths: string[];
  output: string;
  hiddenOutputLines: number;
  thought: string;
}

function tailLines(text: string): { shown: string; hidden: number } {
  const lines = text.trimEnd().split("\n");
  const hidden = Math.max(0, lines.length - outputLineLimit);
  return { shown: lines.slice(hidden).join("\n"), hidden };
}

export function workEntryDetail(entry: Item): WorkEntryDetail | null {
  if (entry.kind === ItemThought) {
    const thought = entry.text.trim();
    if (thought === "") return null;
    return { command: "", input: "", paths: [], output: "", hiddenOutputLines: 0, thought };
  }
  const toolCall = entry.toolCall;
  if (toolCall === undefined) return null;
  const command = toolCall.kind === "execute" ? toolCall.input.trim() : "";
  const paths = [...new Set([...toolCall.diffs.map((diff) => diff.path), ...toolCall.locations])];
  const output = tailLines(toolCall.output);
  const detail = {
    command,
    input: toolCallInputDetail(toolCall) ?? "",
    paths,
    output: output.shown,
    hiddenOutputLines: output.hidden,
    thought: "",
  };
  const empty = detail.command === "" && detail.input === "" && paths.length === 0;
  return empty && detail.output === "" ? null : detail;
}

export const foldedLineLimit = 8;

export function isLongDetail(text: string): boolean {
  return text.split("\n").length > foldedLineLimit || text.length > foldedLineLimit * 60;
}
