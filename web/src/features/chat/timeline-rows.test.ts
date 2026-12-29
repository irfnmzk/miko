import { describe, expect, it } from "vite-plus/test";

import type { Item, ToolCall } from "~/api/types";
import {
  buildTimelineRows,
  rowItemId,
  timelineIsLive,
  timelineNeedsOlderItems,
  timelineRowSpacing,
} from "~/features/chat/timeline-rows";

let nextSecond = 0;

function item(kind: string, patch: Partial<Item> = {}): Item {
  nextSecond += 1;
  const time = new Date(Date.UTC(2026, 0, 1, 0, 0, nextSecond)).toISOString();
  return {
    id: `item-${nextSecond}`,
    sessionId: "session",
    kind,
    role: "",
    text: "",
    createdAt: time,
    updatedAt: time,
    ...patch,
  };
}

function toolCall(status: string, kind = "execute"): ToolCall {
  return {
    id: "call",
    title: "Run tests",
    kind,
    status,
    input: "make test",
    output: "",
    diffs: [],
    locations: [],
  };
}

function rowKinds(items: Item[], running = false, expandedIds: ReadonlySet<string> = new Set()) {
  return buildTimelineRows({ items, running, error: null, expandedIds, showActivity: true }).map(
    (row) => row.kind,
  );
}

function botRowKinds(items: Item[], running: boolean, showActivity: boolean) {
  return buildTimelineRows({
    items,
    running,
    error: null,
    expandedIds: new Set(),
    showActivity,
  }).map((row) => row.kind);
}

describe("timeline live edge", () => {
  it("does not apply running state to a historical window", () => {
    expect(timelineIsLive(true, true)).toBe(false);
    expect(timelineIsLive(true, false)).toBe(true);
  });
});

describe("buildTimelineRows", () => {
  it("folds a finished turn's work behind the turn fold", () => {
    const items = [
      item("message", { role: "user", text: "hi" }),
      item("thought", { text: "planning" }),
      item("tool_call", { toolCall: toolCall("completed") }),
      item("message", { role: "assistant", text: "done" }),
    ];
    expect(rowKinds(items)).toEqual(["user", "turn-fold", "assistant"]);
  });

  it("keeps the bot's earlier messages visible when the turn folds", () => {
    const items = [
      item("message", { role: "user", text: "run the long test" }),
      item("message", { role: "assistant", text: "starting it in the background" }),
      item("tool_call", { toolCall: toolCall("completed") }),
      item("message", { role: "assistant", text: "it is running" }),
      item("thought", { text: "the command ended" }),
      item("message", { role: "assistant", text: "it finished" }),
    ];
    expect(rowKinds(items)).toEqual(["user", "turn-fold", "assistant", "assistant", "assistant"]);
  });

  it("shows the folded work once the fold is expanded", () => {
    const prompt = item("message", { role: "user", text: "hi" });
    const items = [
      prompt,
      item("tool_call", { toolCall: toolCall("completed") }),
      item("message", { role: "assistant", text: "done" }),
    ];
    const expanded = new Set([`turn-fold:${prompt.id}`]);
    expect(rowKinds(items, false, expanded)).toEqual(["user", "turn-fold", "work", "assistant"]);
  });

  it("groups consecutive tool calls and thoughts into one work row while running", () => {
    const items = [
      item("message", { role: "user", text: "hi" }),
      item("thought", { text: "planning" }),
      item("tool_call", { toolCall: toolCall("completed") }),
      item("tool_call", { toolCall: toolCall("in_progress") }),
    ];
    const rows = buildTimelineRows({
      items,
      running: true,
      error: null,
      expandedIds: new Set(),
      showActivity: true,
    });
    expect(rows.map((row) => row.kind)).toEqual(["user", "working", "work"]);
    const work = rows[2];
    expect(work?.kind === "work" ? work.activeEntryIds : []).toEqual([items[3]?.id]);
  });

  it("keeps failed tool calls, notices and errors outside the fold", () => {
    const items = [
      item("message", { role: "user", text: "hi" }),
      item("tool_call", { toolCall: toolCall("completed") }),
      item("tool_call", { toolCall: toolCall("failed") }),
      item("notice", { text: "Stopped." }),
      item("error", { text: "boom" }),
    ];
    expect(rowKinds(items)).toEqual(["user", "turn-fold", "work", "notice", "error"]);
  });

  it("renders each failed provider request once", () => {
    const failure =
      "endpoint answered 400: Missing session ID. Send a CommandCode-Session-Id header with one stable value per conversation. See https://commandcode.ai/docs/provider#session-id";
    const firstPrompt = item("message", { role: "user", text: "first" });
    const firstError = item("error", { text: failure });
    const secondPrompt = item("message", { role: "user", text: "second" });
    const secondError = item("error", { text: failure });
    const rows = buildTimelineRows({
      items: [firstPrompt, firstError, secondPrompt, secondError],
      running: false,
      error: null,
      expandedIds: new Set(),
      showActivity: true,
    });

    expect(rows.filter((row) => row.kind === "error")).toEqual([
      { kind: "error", id: firstError.id, error: failure },
      { kind: "error", id: secondError.id, error: failure },
    ]);
  });

  it("requests older items when a finished page has only hidden work", () => {
    const items = [
      item("thought", { text: "planning" }),
      item("tool_call", { toolCall: toolCall("completed") }),
    ];
    const rows = buildTimelineRows({
      items,
      running: false,
      error: null,
      expandedIds: new Set(),
      showActivity: false,
    });

    expect(rows).toEqual([]);
    expect(timelineNeedsOlderItems(items, false, rows)).toBe(true);
  });

  it("keeps a running line while loading the prompt from an older page", () => {
    const work = [
      item("thought", { text: "planning" }),
      item("tool_call", { toolCall: toolCall("in_progress") }),
    ];
    const partialRows = buildTimelineRows({
      items: work,
      running: true,
      error: null,
      expandedIds: new Set(),
      showActivity: true,
    });

    expect(partialRows.map((row) => row.kind)).toEqual(["working", "work"]);
    expect(timelineNeedsOlderItems(work, true, partialRows)).toBe(true);

    const complete = [item("message", { role: "user", text: "run it" }), ...work];
    const completeRows = buildTimelineRows({
      items: complete,
      running: true,
      error: null,
      expandedIds: new Set(),
      showActivity: true,
    });
    expect(completeRows.map((row) => row.kind)).toEqual(["user", "working", "work"]);
    expect(timelineNeedsOlderItems(complete, true, completeRows)).toBe(false);
  });
});

function botTurn(): Item[] {
  return [
    item("message", { role: "user", text: "check the build" }),
    item("thought", { text: "looking" }),
    item("tool_call", { toolCall: toolCall("completed") }),
    item("plan", { plan: [] }),
    item("message", { role: "assistant", text: "Checking now." }),
    item("tool_call", { toolCall: toolCall("failed") }),
    item("notice", { text: "Stopped." }),
    item("message", { role: "assistant", text: "The build is green." }),
  ];
}

describe("buildTimelineRows with bot activity hidden", () => {
  it("loads the prompt behind a running tool-only page", () => {
    const items = [
      item("thought", { text: "planning" }),
      item("tool_call", { toolCall: toolCall("in_progress") }),
    ];
    const rows = buildTimelineRows({
      items,
      running: true,
      error: null,
      expandedIds: new Set(),
      showActivity: false,
    });

    expect(rows.map((row) => row.kind)).toEqual(["replying"]);
    expect(timelineNeedsOlderItems(items, true, rows)).toBe(true);
  });

  it("shows only the messages of a finished turn", () => {
    expect(botRowKinds(botTurn(), false, false)).toEqual(["user", "assistant", "assistant"]);
  });

  it("shows a secret card in the chat", () => {
    const items = [...botTurn(), item("secret", { role: "assistant", text: "Use github?" })];
    expect(botRowKinds(items, false, false)).toEqual(["user", "assistant", "assistant", "card"]);
  });

  it("keeps errors", () => {
    const items = [...botTurn(), item("error", { text: "boom" })];
    expect(botRowKinds(items, false, false)).toEqual(["user", "assistant", "assistant", "error"]);
  });

  it("ends a running turn with the working indicator instead of the work log", () => {
    const items = [
      item("message", { role: "user", text: "hi" }),
      item("thought", { text: "planning" }),
      item("tool_call", { toolCall: toolCall("in_progress") }),
    ];
    expect(botRowKinds(items, true, false)).toEqual(["user", "replying"]);
  });

  it("holds back a reply while it is still being written, keeping the working indicator", () => {
    const items = [
      item("message", { role: "user", text: "hi" }),
      item("tool_call", { toolCall: toolCall("completed") }),
      item("message", { role: "assistant", text: "Hel" }),
    ];
    const rows = buildTimelineRows({
      items,
      running: true,
      error: null,
      expandedIds: new Set(),
      showActivity: false,
    });
    expect(rows.map((row) => row.kind)).toEqual(["user", "replying"]);
  });
});

describe("buildTimelineRows with bot activity shown", () => {
  it("folds each turn's work like a regular session, keeping the bot's messages", () => {
    expect(botRowKinds(botTurn(), false, true)).toEqual([
      "user",
      "turn-fold",
      "assistant",
      "work",
      "notice",
      "assistant",
    ]);
  });

  it("shows the live work log while running", () => {
    const items = [
      item("message", { role: "user", text: "hi" }),
      item("tool_call", { toolCall: toolCall("in_progress") }),
    ];
    expect(botRowKinds(items, true, true)).toEqual(["user", "working", "work"]);
  });

  it("shows a takeover request in a bot chat even with activity hidden", () => {
    const items = [
      item("message", { role: "user", text: "book the table" }),
      item("tool_call", { toolCall: toolCall("completed") }),
      item("takeover", { text: "Sign in", takeover: { state: "pending", botId: "" } }),
    ];
    expect(botRowKinds(items, false, false)).toEqual(["user", "takeover"]);
  });

  it("keeps a takeover request outside the fold of a finished turn", () => {
    const items = [
      item("message", { role: "user", text: "book the table" }),
      item("tool_call", { toolCall: toolCall("completed") }),
      item("takeover", { text: "Sign in", takeover: { state: "done", botId: "" } }),
      item("message", { role: "assistant", text: "booked" }),
    ];
    expect(botRowKinds(items, false, true)).toEqual(["user", "turn-fold", "takeover", "assistant"]);
  });

  it("keeps a routine result after a finished turn outside the fold, with the reply", () => {
    const items = [
      item("message", { role: "user", text: "status?" }),
      item("tool_call", { toolCall: toolCall("completed") }),
      item("message", { role: "assistant", text: "all good" }),
      item("message", { role: "assistant", text: "2 PRs need review", routine: "GitHub check" }),
    ];
    expect(rowKinds(items)).toEqual(["user", "turn-fold", "assistant", "assistant"]);
  });

  it("keeps a watcher result after a finished turn outside the fold, like a routine result", () => {
    const items = [
      item("message", { role: "user", text: "status?" }),
      item("tool_call", { toolCall: toolCall("completed") }),
      item("message", { role: "assistant", text: "all good" }),
      item("message", { role: "assistant", text: "Ana asked for a review", watcher: "Reviews" }),
    ];
    expect(rowKinds(items)).toEqual(["user", "turn-fold", "assistant", "assistant"]);
  });
});

function botConversation(): Item[] {
  return [
    item("message", { role: "user", text: "ask the tester" }),
    item("bot_message", {
      text: "Is the disk above 80%?",
      botMessage: { fromBotId: "planner", toBotId: "tester", direction: "sent" },
    }),
    item("message", { role: "assistant", text: "Asked them" }),
    item("bot_message", {
      text: "42% used",
      botMessage: { fromBotId: "tester", toBotId: "planner", direction: "reply" },
    }),
    item("message", { role: "assistant", text: "Disk is fine" }),
  ];
}

describe("buildTimelineRows with bot messages", () => {
  it("hides direct messages between bots while bot activity is off", () => {
    expect(botRowKinds(botConversation(), false, false)).toEqual([
      "user",
      "assistant",
      "assistant",
    ]);
  });

  it("shows direct messages between bots with the rest of the bot's activity", () => {
    expect(botRowKinds(botConversation(), true, true)).toEqual([
      "user",
      "working",
      "bot-message",
      "assistant",
      "bot-message",
    ]);
  });
});

describe("rowItemId", () => {
  it("marks a card's row with the card's id so the Needs you list can scroll to it", () => {
    const card = item("question", { text: "Which plan?" });
    const rows = buildTimelineRows({
      items: [item("message", { role: "user", text: "plan it" }), card],
      running: false,
      error: null,
      expandedIds: new Set(),
      showActivity: false,
    });
    expect(rows.map(rowItemId)).toContain(card.id);
  });
});

describe("timelineRowSpacing", () => {
  it("keeps a bot message row as far from the bubble above as from the bubble below", () => {
    const row = { kind: "bot-message" as const, id: "row", item: item("bot_message", {}) };
    const assistant = {
      kind: "assistant" as const,
      id: "reply",
      item: item("message", {}),
    };
    expect(timelineRowSpacing(row)).toBe("pt-2 pb-4");
    expect(timelineRowSpacing(assistant)).toBe("pb-2");
  });
});

describe("buildTimelineRows with cards", () => {
  it("keeps a bot's card outside the fold, where the bot posted it", () => {
    const items = [
      item("message", { role: "user", text: "send the invoice" }),
      item("tool_call", { toolCall: toolCall("completed") }),
      item("approval", { role: "assistant", text: "Send the invoice" }),
      item("message", { role: "assistant", text: "Waiting for you" }),
    ];
    expect(botRowKinds(items, false, false)).toEqual(["user", "card", "assistant"]);
  });
});

describe("buildTimelineRows plan step", () => {
  it("shows the current plan step on the working line while activity is hidden", () => {
    const items = [
      item("message", { role: "user", text: "do it" }),
      item("plan", {
        plan: [
          { content: "a", status: "completed", priority: "" },
          { content: "b", status: "in_progress", priority: "" },
          { content: "c", status: "pending", priority: "" },
        ],
      }),
    ];
    const rows = buildTimelineRows({
      items,
      running: true,
      error: null,
      expandedIds: new Set(),
      showActivity: false,
    });
    expect(rows.at(-1)).toEqual({
      kind: "replying",
      id: "replying-indicator-row",
      activity: "Working",
      step: "Step 2 of 3",
      place: "",
    });
  });
});

describe("buildTimelineRows with thread lines", () => {
  it("shows a thread update as its own line with even space to the bubbles around it", () => {
    const thread = { id: "t1", botId: "dev", title: "Hello report", event: "ready" };
    const items = [
      item("message", { role: "user", text: "start a thread" }),
      item("message", { role: "assistant", text: "Starting it." }),
      item("message", { role: "assistant", text: "", thread }),
    ];
    const rows = buildTimelineRows({
      items,
      running: false,
      error: null,
      expandedIds: new Set(),
      showActivity: true,
    });

    const threadRow = rows.find((row) => row.kind === "thread");

    expect(rows.map((row) => row.kind)).toContain("thread");
    expect(threadRow && timelineRowSpacing(threadRow)).toBe("pt-2 pb-4");
  });

  it("always shows a task's line and request, and other task updates only with bot activity", () => {
    const started = { id: "t1", botId: "dev", title: "Hello report", event: "started" };
    const finished = { id: "t1", botId: "dev", title: "Hello report", event: "finished" };
    const request = { id: "t1", botId: "dev", title: "Hello report", event: "request" };
    const items = [
      item("message", { role: "assistant", text: "Write the report.", thread: request }),
      item("message", { role: "user", text: "start a thread" }),
      item("message", { role: "assistant", text: "", thread: started }),
      item("message", { role: "assistant", text: "Starting it." }),
      item("message", { role: "assistant", text: "", thread: finished }),
    ];
    const rows = buildTimelineRows({
      items,
      running: false,
      error: null,
      expandedIds: new Set(),
      showActivity: false,
    });

    expect(rows.map((row) => row.kind)).toEqual(["thread", "user", "thread", "assistant"]);
  });
});

describe("buildTimelineRows with aside replies", () => {
  it("hides what the bot wrote after bot work unless bot activity is shown", () => {
    const items = [
      item("message", { role: "user", text: "hi" }),
      item("message", { role: "assistant", text: "Hello" }),
      item("message", { role: "assistant", text: "(Posted an update.)", aside: true }),
    ];
    const rows = (showActivity: boolean) =>
      buildTimelineRows({
        items,
        running: false,
        error: null,
        expandedIds: new Set(),
        showActivity,
      })
        .filter((row) => row.kind === "assistant")
        .map((row) => (row.kind === "assistant" ? row.item.text : ""));

    expect(rows(false)).toEqual(["Hello"]);
    expect(rows(true)).toContain("(Posted an update.)");
  });
});
