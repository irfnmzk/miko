import { describe, expect, it } from "vite-plus/test";

import {
  encodeDeviceLink,
  findDesktopHandler,
  readDeviceState,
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

  it("reads the window key only when the desktop app sent one", () => {
    expect(readWindowKey({ key: "abc123" })).toBe("abc123");
    expect(readWindowKey({ key: "" })).toBeNull();
    expect(readWindowKey({})).toBeNull();
    expect(readWindowKey(null)).toBeNull();
  });
});

describe("device state", () => {
  it("reads what the desktop app says about this device", () => {
    const detail = {
      mode: "server",
      server: "https://miko.example.ts.net",
      name: "laptop",
      hostKey: "ssh-ed25519 AAAA",
      computerId: "abc",
      connected: true,
      runtimeChecked: true,
      runtimeProblem: "",
    };
    expect(readDeviceState(detail)).toEqual(detail);
    expect(readDeviceState({ ...detail, connected: "yes" })).toBeNull();
    expect(readDeviceState(null)).toBeNull();
  });

  it("sends the device link as url-safe base64 after the action", () => {
    const payload = encodeDeviceLink({ computerId: "c1", token: "t?>", serverKey: "k" });
    expect(payload).not.toMatch(/[+/=:]/);
    expect(windowActionMessage("key", "device-on", payload)).toBe(
      `miko:window:key:device-on:${payload}`,
    );
    const decoded = atob(payload.replaceAll("-", "+").replaceAll("_", "/"));
    expect(JSON.parse(decoded)).toEqual({ computerId: "c1", token: "t?>", serverKey: "k" });
  });
});
