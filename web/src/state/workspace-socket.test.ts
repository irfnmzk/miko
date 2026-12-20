import { describe, expect, it } from "vite-plus/test";

import { shouldReconnectOnReturn } from "~/state/workspace-socket";

describe("shouldReconnectOnReturn", () => {
  it("keeps a live connection after a short look away", () => {
    expect(shouldReconnectOnReturn({ hiddenForMs: 5_000, open: true })).toBe(false);
  });

  it("reconnects after a long time in the background, even when the socket looks open", () => {
    expect(shouldReconnectOnReturn({ hiddenForMs: 60_000, open: true })).toBe(true);
  });

  it("reconnects at once when the socket is closed", () => {
    expect(shouldReconnectOnReturn({ hiddenForMs: null, open: false })).toBe(true);
  });

  it("keeps the connection when the window was never hidden", () => {
    expect(shouldReconnectOnReturn({ hiddenForMs: null, open: true })).toBe(false);
  });
});
