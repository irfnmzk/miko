import { describe, expect, it } from "vite-plus/test";

import { CrashBoundary } from "~/features/crash/crash-boundary";

describe("CrashBoundary", () => {
  it("switches to the crash screen with the error it caught", () => {
    const error = new Error("render failed");

    expect(CrashBoundary.getDerivedStateFromError(error)).toEqual({ error, failed: true });
  });
});
