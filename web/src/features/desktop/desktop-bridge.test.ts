import { describe, expect, it } from "vite-plus/test";

import {
  findDesktopHandler,
  readDeviceState,
  readWindowKey,
  resizeMessage,
  targetedWindowActionMessage,
  windowActionMessage,
} from "~/features/desktop/desktop-bridge";
import { servesThisServer } from "~/state/device-store";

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

  it("finds the Windows app's message channel in WebView2", () => {
    const sent: string[] = [];
    const webview = {
      postMessage(this: { sent: string[] }, message: string) {
        this.sent.push(message);
      },
      sent,
    };
    const handler = findDesktopHandler({ chrome: { webview } });

    handler?.send("wails:drag");

    expect(sent).toEqual(["wails:drag"]);
  });

  it("finds nothing in a normal browser tab", () => {
    expect(findDesktopHandler({})).toBeNull();
    expect(findDesktopHandler({ webkit: { messageHandlers: {} } })).toBeNull();
    expect(findDesktopHandler({ chrome: {} })).toBeNull();
    expect(findDesktopHandler(null)).toBeNull();
  });

  it("names resize edges the way the window expects", () => {
    expect(resizeMessage("ne")).toBe("wails:resize:ne-resize");
  });

  it("signs window actions with the key the desktop app gave the page", () => {
    expect(windowActionMessage("abc123", "close")).toBe("miko:window:abc123:close");
  });

  it("names the workspace an action is for after the action", () => {
    expect(targetedWindowActionMessage("abc123", "switch", "local")).toBe(
      "miko:window:abc123:switch:local",
    );
    expect(targetedWindowActionMessage("abc123", "forget", "https://miko.example.ts.net")).toBe(
      "miko:window:abc123:forget:https://miko.example.ts.net",
    );
  });

  it("reads the window key only when the desktop app sent one", () => {
    expect(readWindowKey({ key: "abc123" })).toBe("abc123");
    expect(readWindowKey({ key: "" })).toBeNull();
    expect(readWindowKey({})).toBeNull();
    expect(readWindowKey(null)).toBeNull();
  });
});

describe("device state", () => {
  it("reads which server the desktop app uses", () => {
    const detail = {
      mode: "server",
      server: "https://miko.example.ts.net",
      servers: ["https://miko.example.ts.net"],
    };
    expect(readDeviceState(detail)).toEqual({ ...detail, update: null, pcs: [] });
    expect(readDeviceState({ mode: "server" })).toBeNull();
    expect(readDeviceState(null)).toBeNull();
  });

  it("reads an older desktop app's state as having no saved servers", () => {
    expect(readDeviceState({ mode: "local", server: "" })).toEqual({
      mode: "local",
      server: "",
      servers: [],
      update: null,
      pcs: [],
    });
  });

  it("knows this pc already serves the server the window is on", () => {
    const detail = {
      mode: "server",
      server: "https://a.example.com",
      servers: [],
      pcs: ["https://a.example.com"],
    };
    expect(servesThisServer(readDeviceState(detail))).toBe(true);
    expect(servesThisServer(readDeviceState({ ...detail, pcs: [] }))).toBe(false);
  });

  it("reads an available update only with a secure download page", () => {
    const base = { mode: "local", server: "", servers: [] };
    const update = {
      version: "v0.2.0",
      page: "https://github.com/irfnmzk/miko/releases/tag/v0.2.0",
    };
    expect(readDeviceState({ ...base, update })?.update).toEqual(update);
    expect(
      readDeviceState({ ...base, update: { ...update, page: "javascript:alert(1)" } })?.update,
    ).toBeNull();
  });
});
