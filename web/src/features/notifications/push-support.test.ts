import { describe, expect, it } from "vite-plus/test";

import {
  decodeBase64Url,
  type PushFacts,
  pushSupport,
  statusText,
} from "~/features/notifications/push-support";

const desktopChrome: PushFacts = {
  desktopApp: false,
  builtApp: true,
  hasServiceWorker: true,
  hasPushManager: true,
  hasNotification: true,
  appleMobile: false,
  installed: false,
  permission: "default",
};

describe("push support", () => {
  it("is ready in a desktop browser tab", () => {
    expect(pushSupport(desktopChrome)).toBe("ready");
  });

  it("asks an iPhone to add miko to the Home Screen first", () => {
    const safariTab = { ...desktopChrome, appleMobile: true, hasPushManager: false };
    expect(pushSupport(safariTab)).toBe("install-first");
    expect(pushSupport({ ...desktopChrome, appleMobile: true, installed: true })).toBe("ready");
  });

  it("says so when notifications are blocked", () => {
    expect(pushSupport({ ...desktopChrome, permission: "denied" })).toBe("blocked");
  });

  it("leaves the desktop app to its own notifications", () => {
    expect(pushSupport({ ...desktopChrome, desktopApp: true })).toBe("desktop-app");
    expect(statusText("desktop-app", false)).toMatch(/desktop app/);
  });

  it("is unsupported in the dev server, which has no service worker", () => {
    expect(pushSupport({ ...desktopChrome, builtApp: false })).toBe("unsupported");
  });

  it("describes the state of this device", () => {
    expect(statusText("ready", null)).toBe("Checking…");
    expect(statusText("ready", true)).toMatch(/^On\./);
    expect(statusText("install-first", false)).toMatch(/Home Screen/);
  });

  it("decodes the server key from base64url", () => {
    expect(Array.from(decodeBase64Url("AQID_-8"))).toEqual([1, 2, 3, 255, 239]);
  });
});
