import { describe, expect, it } from "vite-plus/test";

import {
  pathFromDesktopEvent,
  pathFromWorkerMessage,
} from "~/features/notifications/notification-link";
import { desktopNoticeTarget } from "~/features/notifications/desktop-notice";
import { openPathMessage } from "~/service-worker/push-notice";

describe("notification links", () => {
  it("opens the chat the service worker asks for", () => {
    expect(pathFromWorkerMessage(openPathMessage("/bots/scout/threads/release"))).toBe(
      "/bots/scout/threads/release",
    );
  });

  it("opens the chat the desktop app asks for", () => {
    expect(pathFromDesktopEvent({ path: "/bots/scout" })).toBe("/bots/scout");
  });

  it("ignores other messages and paths outside miko", () => {
    expect(pathFromWorkerMessage({ type: "other", path: "/bots/scout" })).toBeNull();
    expect(pathFromWorkerMessage(openPathMessage("//evil.example.com"))).toBeNull();
    expect(pathFromDesktopEvent({ path: "https://evil.example.com" })).toBeNull();
    expect(pathFromDesktopEvent({ path: "/\\evil.example.com" })).toBeNull();
  });

  it("hands the desktop app the notice as one JSON target", () => {
    const target = desktopNoticeTarget({
      title: "Scout",
      body: "Done: the build is green.",
      url: "/bots/scout",
      tag: "scout-chat",
    });
    expect(JSON.parse(target)).toEqual({
      title: "Scout",
      body: "Done: the build is green.",
      url: "/bots/scout",
      tag: "scout-chat",
    });
  });
});
