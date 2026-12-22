import { describe, expect, it } from "vite-plus/test";

import { noticeDisplay, openPath } from "~/service-worker/push-notice";

describe("push notice display", () => {
  it("shows the notice and opens its chat", () => {
    const display = noticeDisplay({
      title: "Scout needs you",
      body: "Can I run make deploy?",
      url: "/bots/scout",
      tag: "scout-chat",
    });
    expect(display.title).toBe("Scout needs you");
    expect(display.options.tag).toBe("scout-chat");
    expect(display.options.data.url).toBe("/bots/scout");
  });

  it("falls back to a plain notice when the payload is unreadable", () => {
    expect(noticeDisplay(null).title).toBe("miko");
  });

  it("opens only paths inside miko", () => {
    expect(openPath("https://evil.example.com")).toBe("/");
    expect(openPath("//evil.example.com")).toBe("/");
    expect(openPath("/\\evil.example.com")).toBe("/");
    expect(openPath("/bots/scout")).toBe("/bots/scout");
  });
});
