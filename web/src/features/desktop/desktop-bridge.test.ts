import { describe, expect, it } from "vite-plus/test";

import {
  findDesktopHandler,
  readWindowKey,
  resizeMessage,
  windowActionMessage,
} from "~/features/desktop/desktop-bridge";

describe("desktop bridge", () => {
  it("finds the desktop app's message handler in its webview", () => {
    const sent: string[] = [];
    const external = {
      postMessage(this: { sent: string[] }, message: string) {
        this.sent.push(message);
      },
      sent,
    };
    const handler = findDesktopHandler({ webkit: { messageHandlers: { external } } });

    handler?.send("wails:drag");

    expect(sent).toEqual(["wails:drag"]);
  });

  it("finds nothing in a normal browser tab", () => {
    expect(findDesktopHandler({})).toBeNull();
    expect(findDesktopHandler({ webkit: { messageHandlers: {} } })).toBeNull();
    expect(findDesktopHandler(null)).toBeNull();
  });

  it("names resize edges the way the window expects", () => {
    expect(resizeMessage("ne")).toBe("wails:resize:ne-resize");
  });

  it("signs window actions with the key the desktop app gave the page", () => {
    expect(windowActionMessage("abc123", "close")).toBe("miko:window:abc123:close");
  });

  it("reads the window key only when the desktop app sent one", () => {
    expect(readWindowKey({ key: "abc123" })).toBe("abc123");
    expect(readWindowKey({ key: "" })).toBeNull();
    expect(readWindowKey({})).toBeNull();
    expect(readWindowKey(null)).toBeNull();
  });
});
