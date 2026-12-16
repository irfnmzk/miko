import { describe, expect, it } from "vite-plus/test";

import { chooseFetchStrategy } from "~/service-worker/fetch-strategy";

const origin = "https://miko.example.ts.net";

function strategyFor(path: string, method = "GET", mode = "no-cors", from = origin) {
  return chooseFetchStrategy({ method, mode, url: new URL(path, from), origin });
}

describe("chooseFetchStrategy", () => {
  it("never caches workspace data", () => {
    expect(strategyFor("/api/me")).toBe("network-only");
    expect(strategyFor("/api/bots", "GET", "navigate")).toBe("network-only");
  });

  it("never caches the live connection", () => {
    expect(strategyFor("/ws")).toBe("network-only");
  });

  it("caches hashed build files", () => {
    expect(strategyFor("/assets/index-3f9a.js")).toBe("cache-first");
  });

  it("loads pages from the network first", () => {
    expect(strategyFor("/bots/abc", "GET", "navigate")).toBe("network-first-page");
  });

  it("leaves changes and other sites alone", () => {
    expect(strategyFor("/assets/index-3f9a.js", "POST")).toBe("network-only");
    expect(strategyFor("/assets/x.js", "GET", "cors", "https://cdn.example.com")).toBe(
      "network-only",
    );
  });

  it("leaves other files such as icons to the network", () => {
    expect(strategyFor("/icon-192.png")).toBe("network-only");
  });
});
