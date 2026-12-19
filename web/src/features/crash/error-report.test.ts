import { describe, expect, it } from "vite-plus/test";

import { errorDetails, errorMessage, errorReport } from "~/features/crash/error-report";

const facts = {
  path: "/bots/abc",
  userAgent: "Mozilla/5.0 (Linux; Android 10; K) Chrome/159.0.0.0 Mobile",
  at: new Date("2026-12-19T13:30:00Z"),
  recentErrors: [],
};

describe("errorMessage", () => {
  it("uses the error's own message", () => {
    expect(errorMessage(new TypeError("items is undefined"))).toBe("items is undefined");
  });

  it("uses a thrown string as it is", () => {
    expect(errorMessage("socket closed")).toBe("socket closed");
  });

  it("says the error is unknown when nothing describes it", () => {
    expect(errorMessage(undefined)).toBe("The app stopped with an unknown error.");
    expect(errorMessage(new Error(""))).toBe("The app stopped with an unknown error.");
  });
});

describe("errorDetails", () => {
  it("writes plain values as JSON", () => {
    expect(errorDetails({ code: 7 })).toBe('{\n  "code": 7\n}');
  });

  it("still describes values JSON can't write", () => {
    const looped: { self?: unknown } = {};
    looped.self = looped;
    expect(errorDetails(looped)).toBe("[object Object]");
    expect(errorDetails(undefined)).toBe("undefined");
  });
});

describe("errorReport", () => {
  it("names the page, time and browser above the stack", () => {
    const error = new Error("boom");
    const report = errorReport({ ...facts, error });

    expect(report.split("\n").slice(0, 4)).toEqual([
      "Page: /bots/abc",
      "Time: 2026-12-19T13:30:00.000Z",
      `Browser: ${facts.userAgent}`,
      "",
    ]);
    expect(report).toContain(error.stack);
  });

  it("follows the chain of causes", () => {
    const error = new Error("render failed", { cause: new Error("bad data") });

    expect(errorReport({ ...facts, error })).toContain("Caused by:\nError: bad data");
  });

  it("lists the errors the page saw before the crash", () => {
    const report = errorReport({
      ...facts,
      error: new Error("boom"),
      recentErrors: ["Failed to fetch dynamically imported module"],
    });

    expect(report.endsWith("Recent errors:\nFailed to fetch dynamically imported module")).toBe(
      true,
    );
  });
});
