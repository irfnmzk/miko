import { describe, expect, it } from "vite-plus/test";

import { inviteFrom, reachableFromApp, serverName, serverOrigin } from "./pairing-link";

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

  it("reaches https anywhere but plain http only on a tailnet", () => {
    expect(reachableFromApp("https://miko.example.com")).toBe(true);
    expect(reachableFromApp("http://desk.tail.ts.net:7420")).toBe(true);
    expect(reachableFromApp("http://192.168.1.4:7420")).toBe(false);
  });

  it("names a server by its host", () => {
    expect(serverName("http://desk.tail.ts.net:7420")).toBe("desk.tail.ts.net");
  });
});
