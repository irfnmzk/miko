import { describe, expect, it } from "vite-plus/test";

import { accountLine, limitLine, limitName } from "~/features/harnesses/cli/limit-text";

describe("CLI harness limit text", () => {
  it("names the windows the CLIs report", () => {
    expect(limitName({ kind: "five_hour", name: "" })).toBe("5-hour limit");
    expect(limitName({ kind: "seven_day", name: "" })).toBe("Weekly limit");
    expect(limitName({ kind: "thirty_day", name: "" })).toBe("Monthly limit");
    expect(limitName({ kind: "seven_day_overage", name: "" })).toBe("seven day overage");
  });

  it("puts a limit's own name before its window", () => {
    expect(limitName({ kind: "seven_day", name: "Gemini Models" })).toBe(
      "Gemini Models · weekly limit",
    );
  });

  it("shows how much is used and when it resets", () => {
    const line = limitLine({
      kind: "five_hour",
      name: "",
      percent: 22.6,
      resetsAt: "2026-12-22T14:00:00Z",
      reached: false,
    });
    expect(line.startsWith("23% used · resets ")).toBe(true);
  });

  it("says when a limit is reached", () => {
    const line = limitLine({
      kind: "five_hour",
      name: "",
      percent: 100,
      resetsAt: "",
      reached: true,
    });
    expect(line).toBe("Limit reached");
  });

  it("names the signed-in account and its plan", () => {
    expect(accountLine("rina@example.com", "")).toBe("Signed in as rina@example.com");
    expect(accountLine("", "")).toBe("Signed in");
    expect(accountLine("rina@example.com", "plus")).toBe("Signed in as rina@example.com · Plus");
  });
});
