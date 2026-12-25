import { describe, expect, it } from "vite-plus/test";

import {
  canStartOlderPageLoad,
  historyIsLoading,
  olderPageBoundary,
  olderPageLoadStatus,
  type OlderPageLoadAttempt,
} from "~/features/chat/older-page-load";

describe("older chat page loading", () => {
  const boundary = olderPageBoundary("session", "first");

  it("shares one loading attempt between automatic and scroll loading", () => {
    const attempt: OlderPageLoadAttempt = { scope: "session", boundary, status: "loading" };

    expect(canStartOlderPageLoad(attempt, boundary, false)).toBe(false);
    expect(canStartOlderPageLoad(attempt, boundary, true)).toBe(false);
  });

  it("stops automatic loading after failure and allows a deliberate retry", () => {
    const attempt: OlderPageLoadAttempt = { scope: "session", boundary, status: "failed" };

    expect(canStartOlderPageLoad(attempt, boundary, false)).toBe(false);
    expect(canStartOlderPageLoad(attempt, boundary, true)).toBe(true);
    expect(historyIsLoading(true, true, olderPageLoadStatus(attempt, boundary))).toBe(false);
  });

  it("starts automatically when the loaded boundary advances", () => {
    const attempt: OlderPageLoadAttempt = { scope: "session", boundary, status: "complete" };
    const nextBoundary = olderPageBoundary("session", "older");

    expect(olderPageLoadStatus(attempt, nextBoundary)).toBe("idle");
    expect(canStartOlderPageLoad(attempt, nextBoundary, false)).toBe(true);
    expect(historyIsLoading(true, true, olderPageLoadStatus(attempt, nextBoundary))).toBe(true);
  });
});
