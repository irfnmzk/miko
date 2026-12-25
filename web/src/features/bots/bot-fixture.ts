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
    position: 0,
    shared: false,
    sharedWithAll: false,
    job: { version: 0, text: "", source: "", createdAt: "" },
    running: false,
    computer: "sleeping",
    computerId: "built-in",
    computerStep: "",
    computerProblem: "",
    save: { savedAt: "", bytes: 0, files: 0, error: "" },
    lastReply: "",
    lastReplyAt: "",
    workingIn: "",
    needsYou: false,
    waiting: [],
    createdAt: "2026-01-01T00:00:00Z",
    updatedAt: "2026-01-01T00:00:00Z",
    ...patch,
  };
}
