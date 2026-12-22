import { describe, expect, it } from "vite-plus/test";

import { accountLine, limitLine, limitName } from "~/features/harnesses/claude/limit-text";

describe("claude limit text", () => {
  it("names the windows Claude Code reports", () => {
    expect(limitName("five_hour")).toBe("5-hour limit");
    expect(limitName("seven_day")).toBe("Weekly limit");
    expect(limitName("seven_day_overage")).toBe("seven day overage");
  });

  it("shows how much is used and when it resets", () => {
    const line = limitLine({
      kind: "five_hour",
      percent: 22.6,
      resetsAt: "2026-12-22T14:00:00Z",
      reached: false,
    });
    expect(line.startsWith("23% used · resets ")).toBe(true);
  });

  it("says when a limit is reached", () => {
    const line = limitLine({ kind: "five_hour", percent: 100, resetsAt: "", reached: true });
    expect(line).toBe("Limit reached");
  });

  it("names the signed-in account", () => {
    expect(accountLine("rina@example.com")).toBe("Signed in as rina@example.com");
    expect(accountLine("")).toBe("Signed in");
  });
});
