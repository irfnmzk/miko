import { describe, expect, it } from "vite-plus/test";

import type { Connection } from "~/api/types";
import { botNames, connectionStatusView } from "~/features/connections/connection-status";

function connection(overrides: Partial<Connection>): Connection {
  return {
    id: "c1",
    name: "linear",
    title: "Linear",
    url: "https://mcp.linear.app/mcp",
    domain: "mcp.linear.app",
    icon: "",
    website: "",
    authKind: "oauth",
    status: "connected",
    lastError: "",
    toolCount: 3,
    changedTools: 0,
    botIds: [],
    ...overrides,
  };
}

describe("connectionStatusView", () => {
  it("shows a connected server as good", () => {
    expect(connectionStatusView(connection({}))).toEqual({ tone: "good", text: "Connected" });
  });

  it("asks to sign in again when the token is gone", () => {
    expect(connectionStatusView(connection({ status: "needs_sign_in" })).text).toBe(
      "Sign in again",
    );
  });

  it("warns when tools changed their description", () => {
    expect(connectionStatusView(connection({ changedTools: 2 })).tone).toBe("warning");
  });
});

describe("botNames", () => {
  it("names the granted bots it knows and skips the rest", () => {
    const names = new Map([
      ["b1", "Ada"],
      ["b2", "Rex"],
    ]);
    expect(botNames(connection({ botIds: ["b1", "gone", "b2"] }), names)).toBe("Ada, Rex");
  });
});
