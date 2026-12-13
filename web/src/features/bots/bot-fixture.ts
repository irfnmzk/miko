import type { Bot } from "~/api/types";

export function botFixture(patch: Partial<Bot> = {}): Bot {
  return {
    id: "bot",
    name: "Scout",
    pictureShape: "circle",
    pictureColor: "blue",
    label: "",
    sessionId: "session",
    pinned: false,
    hidden: false,
    job: { version: 0, text: "", source: "", createdAt: "" },
    running: false,
    lastReplyAt: "",
    createdAt: "2026-01-01T00:00:00Z",
    updatedAt: "2026-01-01T00:00:00Z",
    ...patch,
  };
}
