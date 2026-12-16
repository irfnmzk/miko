import type { Bot } from "~/api/types";

export function botFixture(patch: Partial<Bot> = {}): Bot {
  return {
    id: "bot",
    ownerId: "me",
    name: "Scout",
    picture: { shape: "circle", eyes: "dot", mouth: "smile", color: "blue" },
    label: "",
    sessionId: "session",
    pinned: false,
    hidden: false,
    sectionId: "",
    job: { version: 0, text: "", source: "", createdAt: "" },
    running: false,
    computer: "sleeping",
    computerId: "built-in",
    save: { savedAt: "", bytes: 0, files: 0, error: "" },
    lastReply: "",
    lastReplyAt: "",
    workingIn: "",
    needsYou: false,
    waiting: [],
    threads: { askFirst: false, maxOpen: 3, closeReadyDays: 7 },
    createdAt: "2026-01-01T00:00:00Z",
    updatedAt: "2026-01-01T00:00:00Z",
    ...patch,
  };
}
