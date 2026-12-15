import type { Group } from "~/api/types";

export function groupFixture(patch: Partial<Group> = {}): Group {
  return {
    id: "group",
    name: "Launch",
    sessionId: "group-session",
    botIds: [],
    waitingBotIds: [],
    lastMessage: "",
    lastSpeakerId: "",
    lastMessageAt: "",
    needsYou: false,
    waiting: [],
    createdAt: "2026-01-01T00:00:00Z",
    updatedAt: "2026-01-01T00:00:00Z",
    ...patch,
  };
}
