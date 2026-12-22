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
    expect(readDeviceState(detail)).toEqual({
      ...detail,
      appVersion: null,
      update: null,
      pcs: [],
    });
    expect(readDeviceState({ mode: "server" })).toBeNull();
    expect(readDeviceState(null)).toBeNull();
  });

  it("reads an older desktop app's state as having no saved servers", () => {
    expect(readDeviceState({ mode: "local", server: "" })).toEqual({
      mode: "local",
      server: "",
      servers: [],
      appVersion: null,
      update: null,
      pcs: [],
    });
  });

  it("reads which version of the desktop app is running", () => {
    const detail = { mode: "server", server: "https://a.example.com", appVersion: "v0.1.21" };
    expect(readDeviceState(detail)?.appVersion).toBe("v0.1.21");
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
    expect(readDeviceState({ ...base, update })?.update).toEqual({
      ...update,
      download: null,
      updatedBy: null,
      updating: false,
      problem: null,
    });
    expect(
      readDeviceState({ ...base, update: { ...update, page: "javascript:alert(1)" } })?.update,
    ).toBeNull();
  });

  it("reads the update's download only when it is secure", () => {
    const base = { mode: "local", server: "", servers: [] };
    const update = {
      version: "v0.2.0",
      page: "https://github.com/irfnmzk/miko/releases/tag/v0.2.0",
      download:
        "https://github.com/irfnmzk/miko/releases/download/v0.2.0/miko-desktop_0.2.0_amd64.deb",
    };
    expect(readDeviceState({ ...base, update })?.update?.download).toBe(update.download);
    expect(
      readDeviceState({ ...base, update: { ...update, download: "javascript:alert(1)" } })?.update
        ?.download,
    ).toBeNull();
  });

  it("reads how the update is installed and how far it got", () => {
    const base = { mode: "local", server: "", servers: [] };
    const update = {
      version: "v0.2.0",
      page: "https://github.com/irfnmzk/miko/releases/tag/v0.2.0",
      updatedBy: "app",
      progress: "updating",
      problem: "download failed",
    };
    expect(readDeviceState({ ...base, update })?.update).toMatchObject({
      updatedBy: "app",
      updating: true,
      problem: "download failed",
    });
    expect(
      readDeviceState({ ...base, update: { ...update, updatedBy: "snap" } })?.update?.updatedBy,
    ).toBeNull();
  });
});
