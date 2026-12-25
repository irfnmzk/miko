import { arrangeTaskLines } from "~/features/chat/place-task-lines";
import type { Item } from "~/api/types";
import {
  ItemApproval,
  ItemConnection,
  ItemBotMessage,
  ItemComputer,
  ItemError,
  ItemHandoff,
  ItemMessage,
  ItemNotice,
  ItemPlan,
  ItemQuestion,
  ItemSecret,
  ItemSignIn,
  ItemTakeover,
  ItemThought,
  ItemToolCall,
  ThreadEventRequest,
  ThreadEventStarted,
} from "~/api/types";
import { currentStepLabel } from "~/features/chat/plan-progress";
import { toolCallFailed, toolCallIsRunning } from "~/features/chat/tool-call-status";
import { workingStep } from "~/features/chat/working-step";

export interface WorkTimelineRow {
  kind: "work";
  id: string;
  entries: Item[];
  activeEntryIds: string[];
  expanded: boolean;
}

export type TimelineRow =
  | { kind: "user"; id: string; item: Item }
  | {
      kind: "turn-fold";
      id: string;
      durationMs: number;
      expanded: boolean;
      itemIds: string[];
    }
  | { kind: "working"; id: string; startedAt: string }
  | { kind: "replying"; id: string; activity: string; step: string; place: string }
  | { kind: "assistant"; id: string; item: Item; taskLines?: Item[] }
  | WorkTimelineRow
  | { kind: "plan"; id: string; item: Item }
  | { kind: "notice"; id: string; item: Item }
  | { kind: "takeover"; id: string; item: Item }
  | { kind: "handoff"; id: string; item: Item }
  | { kind: "bot-message"; id: string; item: Item }
  | { kind: "card"; id: string; item: Item }
  | { kind: "time"; id: string; date: string }
  | { kind: "thread"; id: string; item: Item }
  | { kind: "error"; id: string; error: string };

interface TimelineInput {
  items: Item[];
  running: boolean;
  error: string | null;
  expandedIds: ReadonlySet<string>;
  showActivity: boolean;
  computerStep?: string;
}

interface Turn {
  prompt: Item | null;
  items: Item[];
}

interface TurnContext {
  live: boolean;
  streamingItemId: string | null;
  expandedIds: ReadonlySet<string>;
  attached: ReadonlyMap<string, Item[]>;
}

function isUserMessage(item: Item): boolean {
  return item.kind === ItemMessage && item.role === "user";
}

function startsTurn(item: Item): boolean {
  return isUserMessage(item);
}

function isAssistantMessage(item: Item): boolean {
  return item.kind === ItemMessage && item.role !== "user";
}

function isStandingResult(item: Item): boolean {
  return Boolean(item.routine) || Boolean(item.watcher) || Boolean(item.thread);
}

function isRoutineOrWatcherResult(item: Item): boolean {
  return isAssistantMessage(item) && isStandingResult(item);
}

function isTurnReply(item: Item): boolean {
  return isAssistantMessage(item) && !isStandingResult(item);
}

function isWorkEntry(item: Item): boolean {
  return item.kind === ItemToolCall || item.kind === ItemThought;
}

const cardKinds = new Set([
  ItemApproval,
  ItemQuestion,
  ItemConnection,
  ItemSignIn,
  ItemComputer,
  ItemSecret,
]);

function isCard(item: Item): boolean {
  return cardKinds.has(item.kind);
}

export function splitTurns(items: Item[]): Turn[] {
  const turns: Turn[] = [];
  let current: Turn = { prompt: null, items: [] };
  const finish = () => {
    if (current.prompt !== null || current.items.length > 0) {
      turns.push({ prompt: current.prompt, items: current.items });
    }
  };
  for (const item of items) {
    if (startsTurn(item)) {
      finish();
      current = { prompt: item, items: [] };
      continue;
    }
    current.items.push(item);
  }
  finish();
  return turns;
}

const unfoldedKinds = new Set([ItemError, ItemNotice, ItemTakeover, ...cardKinds]);

function staysOutsideFold(item: Item): boolean {
  if (unfoldedKinds.has(item.kind) || isAssistantMessage(item)) return true;
  if (isRoutineOrWatcherResult(item)) return true;
  return item.kind === ItemToolCall && toolCallFailed(item.toolCall);
}

export function foldedItemIds(items: Item[]): Set<string> {
  const terminalIndex = items.findLastIndex(isTurnReply);
  const foldEnd = terminalIndex === -1 ? items.length : terminalIndex;
  const folded = new Set<string>();
  for (const item of items.slice(0, foldEnd)) {
    if (!staysOutsideFold(item)) folded.add(item.id);
  }
  return folded;
}

function turnDurationMs(prompt: Item, items: Item[]): number {
  const startMs = Date.parse(prompt.createdAt);
  const endMs = Math.max(...items.map((item) => Date.parse(item.updatedAt)));
  const durationMs = endMs - startMs;
  return Number.isFinite(durationMs) ? Math.max(0, durationMs) : 0;
}

function isActiveEntry(entry: Item, context: TurnContext): boolean {
  if (!context.live) return false;
  if (entry.kind === ItemThought) return entry.id === context.streamingItemId;
  return toolCallIsRunning(entry.toolCall);
}

function workRow(entries: Item[], context: TurnContext): WorkTimelineRow {
  const id = `work:${entries[0]?.id ?? ""}`;
  return {
    kind: "work",
    id,
    entries,
    activeEntryIds: entries
      .filter((entry) => isActiveEntry(entry, context))
      .map((entry) => entry.id),
    expanded: context.expandedIds.has(id),
  };
}

function assistantRow(item: Item, taskLines: Item[] | undefined): TimelineRow {
  if (taskLines === undefined) return { kind: "assistant", id: item.id, item };
  return { kind: "assistant", id: item.id, item, taskLines };
}

function itemRow(item: Item, context: TurnContext): TimelineRow | null {
  switch (item.kind) {
    case ItemMessage:
      if (item.thread) return { kind: "thread", id: item.id, item };
      if (item.id === context.streamingItemId) return null;
      return assistantRow(item, context.attached.get(item.id));
    case ItemPlan:
      return { kind: "plan", id: item.id, item };
    case ItemNotice:
      return { kind: "notice", id: item.id, item };
    case ItemTakeover:
      return { kind: "takeover", id: item.id, item };
    case ItemHandoff:
      return { kind: "handoff", id: item.id, item };
    case ItemBotMessage:
      return { kind: "bot-message", id: item.id, item };
    case ItemApproval:
    case ItemQuestion:
    case ItemConnection:
    case ItemSignIn:
    case ItemComputer:
    case ItemSecret:
      return { kind: "card", id: item.id, item };
    case ItemError:
      return { kind: "error", id: item.id, error: item.text };
  }
  return null;
}

function itemRows(items: Item[], context: TurnContext): TimelineRow[] {
  const rows: TimelineRow[] = [];
  let workEntries: Item[] = [];
  for (const item of items) {
    if (isWorkEntry(item)) {
      workEntries.push(item);
      continue;
    }
    if (workEntries.length > 0) rows.push(workRow(workEntries, context));
    workEntries = [];
    const row = itemRow(item, context);
    if (row !== null) rows.push(row);
  }
  if (workEntries.length > 0) rows.push(workRow(workEntries, context));
  return rows;
}

function settledTurnRows(turn: Turn, prompt: Item, context: TurnContext): TimelineRow[] {
  const folded = foldedItemIds(turn.items);
  if (folded.size === 0) return itemRows(turn.items, context);
  const foldId = `turn-fold:${prompt.id}`;
  const expanded = context.expandedIds.has(foldId);
  const visibleItems = expanded ? turn.items : turn.items.filter((item) => !folded.has(item.id));
  const durationMs = turnDurationMs(prompt, turn.items);
  return [
    { kind: "turn-fold", id: foldId, durationMs, expanded, itemIds: [...folded] },
    ...itemRows(visibleItems, context),
  ];
}

function promptRow(prompt: Item): TimelineRow {
  return { kind: "user", id: prompt.id, item: prompt };
}

function workingRow(startedAt: string): TimelineRow {
  return { kind: "working", id: "working-indicator-row", startedAt };
}

function turnRows(turn: Turn, context: TurnContext): TimelineRow[] {
  const prompt = turn.prompt;
  if (prompt === null) {
    const rows = itemRows(turn.items, context);
    const first = turn.items[0];
    return context.live && first !== undefined ? [workingRow(first.createdAt), ...rows] : rows;
  }
  const userRow = promptRow(prompt);
  if (!context.live) return [userRow, ...settledTurnRows(turn, prompt, context)];
  return [userRow, workingRow(prompt.createdAt), ...itemRows(turn.items, context)];
}

function isThreadChangeLine(item: Item): boolean {
  return item.thread !== undefined && item.thread.event !== ThreadEventRequest;
}

function isTaskLine(item: Item): boolean {
  return item.thread?.event === ThreadEventStarted;
}

function isShownWithoutActivity(item: Item): boolean {
  if (isTaskLine(item)) return true;
  if (item.aside === true) return false;
  if (isThreadChangeLine(item)) return false;
  return (
    isAssistantMessage(item) ||
    item.kind === ItemError ||
    item.kind === ItemTakeover ||
    item.kind === ItemHandoff ||
    cardKinds.has(item.kind)
  );
}

function latestPlanStep(items: Item[]): string {
  const plan = items.findLast((item) => item.kind === ItemPlan)?.plan ?? [];
  return currentStepLabel(plan);
}

function messageTurnRows(turn: Turn, context: TurnContext): TimelineRow[] {
  const showsPrompt = turn.prompt !== null;
  const rows: TimelineRow[] = showsPrompt && turn.prompt ? [promptRow(turn.prompt)] : [];
  for (const item of turn.items.filter(isShownWithoutActivity)) {
    const row = itemRow(item, context);
    if (row !== null) rows.push(row);
  }
  if (context.live) {
    rows.push({
      kind: "replying",
      id: "replying-indicator-row",
      activity: workingStep(turn.items),
      step: latestPlanStep(turn.items),
      place: "",
    });
  }
  return rows;
}

function turnContext(
  turn: Turn,
  live: boolean,
  expandedIds: ReadonlySet<string>,
  attached: ReadonlyMap<string, Item[]>,
): TurnContext {
  const lastItem = turn.items.findLast((item) => !isCard(item));
  const streamingItemId = live && lastItem ? lastItem.id : null;
  return { live, streamingItemId, expandedIds, attached };
}

export function buildTimelineRows(input: TimelineInput): TimelineRow[] {
  const arranged = arrangeTaskLines(input.items);
  const turns = splitTurns(arranged.items);
  const rows = turns.flatMap((turn, index) => {
    const live = input.running && index === turns.length - 1;
    const context = turnContext(turn, live, input.expandedIds, arranged.attached);
    return input.showActivity ? turnRows(turn, context) : messageTurnRows(turn, context);
  });
  if (input.running && input.computerStep) showComputerStep(rows, input.computerStep);
  if (input.error) rows.push({ kind: "error", id: "turn-error-row", error: input.error });
  return rows;
}

function showComputerStep(rows: TimelineRow[], computerStep: string) {
  const activity = computerStep.replace(/…$/, "");
  const index = rows.findIndex((row) => row.kind === "replying");
  const replying: TimelineRow = {
    kind: "replying",
    id: "replying-indicator-row",
    activity,
    step: "",
    place: "",
  };
  if (index === -1) {
    rows.push(replying);
    return;
  }
  rows[index] = replying;
}

export function timelineIsLive(running: boolean, hasNewer: boolean): boolean {
  return running && !hasNewer;
}

export function timelineNeedsOlderItems(
  items: Item[],
  running: boolean,
  rows: TimelineRow[],
): boolean {
  if (items.length === 0) return false;
  if (rows.length === 0) return true;
  if (!running) return false;
  const turns = splitTurns(arrangeTaskLines(items).items);
  return turns.at(-1)?.prompt === null;
}

export function rowItemId(row: TimelineRow): string | undefined {
  return "item" in row ? row.item.id : undefined;
}

export function rowIncludesItem(row: TimelineRow, itemId: string): boolean {
  if (rowItemId(row) === itemId) return true;
  if (row.kind === "work") return row.entries.some((item) => item.id === itemId);
  return row.kind === "assistant" && row.taskLines?.some((item) => item.id === itemId) === true;
}

export function timelineRowSpacing(row: TimelineRow): string {
  if (row.kind === "replying") return "pb-2";
  if (row.kind === "turn-fold" || row.kind === "working") return "pb-1.5";
  if (row.kind === "time") return "pt-2 pb-2";
  if (row.kind === "thread")
    return row.item.thread?.event === ThreadEventStarted ? "pt-2 pb-1" : "pt-2 pb-4";
  if (row.kind === "bot-message" || row.kind === "handoff") return "pt-2 pb-4";
  if (row.kind === "assistant" || row.kind === "card") return "pb-2";
  if (row.kind === "user") return "pt-2 pb-4";
  if (row.kind === "work" || row.kind === "plan" || row.kind === "notice") return "pb-2";
  return "pb-4";
}
