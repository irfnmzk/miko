import { isDesktopWindow } from "~/features/desktop/desktop-bridge";
import type { PushFacts } from "~/features/notifications/push-support";

function isAppleMobile(): boolean {
  if (/iPhone|iPad|iPod/.test(navigator.userAgent)) return true;
  return navigator.userAgent.includes("Macintosh") && navigator.maxTouchPoints > 1;
}

function isInstalled(): boolean {
  if ("standalone" in navigator && navigator.standalone === true) return true;
  return window.matchMedia("(display-mode: standalone)").matches;
}

export function readPushFacts(): PushFacts {
  const hasNotification = "Notification" in window;
  return {
    desktopApp: isDesktopWindow(),
    builtApp: import.meta.env.PROD,
    hasServiceWorker: "serviceWorker" in navigator,
    hasPushManager: "PushManager" in window,
    hasNotification,
    appleMobile: isAppleMobile(),
    installed: isInstalled(),
    permission: hasNotification ? Notification.permission : "unknown",
  };
}
