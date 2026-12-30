import { describe, expect, it } from "vite-plus/test";

import {
  inviteFrom,
  reachableFromApp,
  serverLocation,
  serverName,
  serverOrigin,
} from "./pairing-link";

const code = "AbCdEfGhIjKlMnOpQrStUvWxYz0";

describe("pairing links", () => {
  it("reads the server and code from a desktop's app link", () => {
    const link = `miko://pair?server=http%3A%2F%2Fdesk.tail.ts.net%3A7420#code=${code}`;
    expect(inviteFrom(link)).toEqual({ server: "http://desk.tail.ts.net:7420", code });
  });

  it("reads a remote workspace's web pairing link", () => {
    expect(inviteFrom(`  https://miko.example.com/pair#code=${code} `)).toEqual({
      server: "https://miko.example.com",
      code,
    });
  });

  it("refuses links without a code or a server", () => {
    expect(inviteFrom("miko://pair?server=http%3A%2F%2Fdesk.tail.ts.net#code=short")).toBeNull();
    expect(inviteFrom(`miko://pair#code=${code}`)).toBeNull();
    expect(inviteFrom(`https://miko.example.com/other#code=${code}`)).toBeNull();
    expect(inviteFrom("not a link")).toBeNull();
  });

  it("keeps only the origin of a server address", () => {
    expect(serverOrigin("https://miko.example.com/bots/1?x=2")).toBe("https://miko.example.com");
    expect(serverOrigin("ftp://miko.example.com")).toBeNull();
  });

  it("shows a saved workspace's safe origin without pairing details", () => {
    expect(
      serverLocation(
        "https://member:password@desk.example.test:7420/bots/1?token=secret#code=secret",
      ),
    ).toBe("https://desk.example.test:7420");
    expect(serverLocation("miko://pair?server=https%3A%2F%2Fdesk.example.test#code=secret")).toBe(
      "Location unavailable",
    );
  });

  it("reaches https anywhere but plain http only on a tailnet", () => {
    expect(reachableFromApp("https://miko.example.com", false)).toBe(true);
    expect(reachableFromApp("http://desk.tail.ts.net:7420", false)).toBe(true);
    expect(reachableFromApp("http://203.0.113.9:7420", false)).toBe(false);
    expect(reachableFromApp("http://example.com:7420", false)).toBe(false);
  });

  it("reaches a server on the local network over plain http", () => {
    expect(reachableFromApp("http://192.168.1.4:7420", false)).toBe(true);
    expect(reachableFromApp("http://10.0.0.8:7420", false)).toBe(true);
    expect(reachableFromApp("http://172.20.1.2:7420", false)).toBe(true);
    expect(reachableFromApp("http://172.32.1.2:7420", false)).toBe(false);
  });

  it("reaches this PC's localhost only in a development build", () => {
    expect(reachableFromApp("http://localhost:7420", true)).toBe(true);
    expect(reachableFromApp("http://127.0.0.1:7420", true)).toBe(true);
    expect(reachableFromApp("http://localhost:7420", false)).toBe(false);
    expect(reachableFromApp("http://203.0.113.9:7420", true)).toBe(false);
  });

  it("names a server by its host", () => {
    expect(serverName("http://desk.tail.ts.net:7420")).toBe("desk.tail.ts.net");
  });
});
