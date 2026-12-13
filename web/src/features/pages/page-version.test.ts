import { describe, expect, it } from "vite-plus/test";

import type { Item } from "~/api/types";
import { pageVersion } from "~/features/pages/page-version";

function message(id: string, role: string, updatedAt: string): Item {
  return { id, sessionId: "s1", kind: "message", role, text: "", createdAt: updatedAt, updatedAt };
}

describe("pageVersion", () => {
  const finished = [
    message("1", "user", "2026-12-13T10:00:00Z"),
    message("2", "assistant", "2026-12-13T10:00:05Z"),
  ];

  it("follows the last item once the turn ends", () => {
    expect(pageVersion(finished, false)).toBe(String(Date.parse("2026-12-13T10:00:05Z")));
    expect(pageVersion([], false)).toBe("");
  });

  it("holds the version from before the running turn", () => {
    const running = [
      ...finished,
      message("3", "user", "2026-12-13T10:01:00Z"),
      message("4", "assistant", "2026-12-13T10:01:02Z"),
    ];
    expect(pageVersion(running, true)).toBe(pageVersion(finished, false));
    expect(pageVersion([message("1", "user", "2026-12-13T10:00:00Z")], true)).toBe("");
  });
});
