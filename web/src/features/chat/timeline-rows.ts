import type { Message } from "~/api/types";

export type TimelineRow =
  | { kind: "user"; id: string; message: Message }
  | { kind: "turn-fold"; id: string; durationMs: number }
  | { kind: "assistant"; id: string; message: Message }
  | { kind: "working"; id: string; startedAt: string }
  | { kind: "streaming"; id: string; text: string }
  | { kind: "error"; id: string; error: string };

interface TimelineInput {
  messages: Message[];
  streamingText: string;
  running: boolean;
  error: string | null;
}

function turnDurationMs(userMessage: Message, assistantMessage: Message): number {
  const durationMs = Date.parse(assistantMessage.createdAt) - Date.parse(userMessage.createdAt);
  return Number.isFinite(durationMs) ? Math.max(0, durationMs) : 0;
}

function messageRows(messages: Message[]): TimelineRow[] {
  const rows: TimelineRow[] = [];
  let turnPrompt: Message | null = null;
  for (const message of messages) {
    if (message.role === "user") {
      rows.push({ kind: "user", id: message.id, message });
      turnPrompt = message;
      continue;
    }
    if (turnPrompt !== null) {
      const durationMs = turnDurationMs(turnPrompt, message);
      rows.push({ kind: "turn-fold", id: `turn-fold:${message.id}`, durationMs });
      turnPrompt = null;
    }
    rows.push({ kind: "assistant", id: message.id, message });
  }
  return rows;
}

function lastUserMessage(messages: Message[]): Message | undefined {
  return messages.findLast((message) => message.role === "user");
}

export function buildTimelineRows(input: TimelineInput): TimelineRow[] {
  const rows = messageRows(input.messages);
  const prompt = lastUserMessage(input.messages);
  if (input.running && prompt) {
    rows.push({ kind: "working", id: "working-indicator-row", startedAt: prompt.createdAt });
  }
  if (input.streamingText.length > 0) {
    rows.push({ kind: "streaming", id: "streaming-assistant-row", text: input.streamingText });
  }
  if (input.error) rows.push({ kind: "error", id: "turn-error-row", error: input.error });
  return rows;
}

export function timelineRowSpacing(row: TimelineRow): string {
  if (row.kind === "turn-fold" || row.kind === "working") return "pb-1.5";
  if (row.kind === "assistant" || row.kind === "streaming") return "pb-2";
  return "pb-4";
}
