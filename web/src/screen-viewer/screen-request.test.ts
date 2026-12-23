import { describe, expect, it } from "vite-plus/test";

import { isScreenRequest, screenProtocols, screenSocketUrl } from "~/screen-viewer/screen-request";

describe("screen viewer", () => {
  it("accepts only a full request from the app", () => {
    expect(isScreenRequest({ botId: "b1", ticket: "t", control: false })).toBe(true);
    expect(isScreenRequest({ botId: "b1", ticket: "t" })).toBe(false);
    expect(isScreenRequest("b1")).toBe(false);
  });

  it("connects to the bot's screen on the page's own host", () => {
    expect(screenSocketUrl("http:", "desk.tail.ts.net:7420", "b 1")).toBe(
      "ws://desk.tail.ts.net:7420/api/bots/b%201/screen",
    );
    expect(screenSocketUrl("https:", "miko.example.com", "b1")).toBe(
      "wss://miko.example.com/api/bots/b1/screen",
    );
  });

  it("carries the ticket in the protocols, not the address", () => {
    expect(screenProtocols("abc")).toEqual(["binary", "miko-ticket.abc"]);
  });
});
