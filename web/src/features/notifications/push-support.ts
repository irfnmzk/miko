export type PushSupport = "ready" | "install-first" | "blocked" | "unsupported" | "desktop-app";

export interface PushFacts {
  desktopApp: boolean;
  builtApp: boolean;
  hasServiceWorker: boolean;
  hasPushManager: boolean;
  hasNotification: boolean;
  appleMobile: boolean;
  installed: boolean;
  permission: NotificationPermission | "unknown";
}

export function pushSupport(facts: PushFacts): PushSupport {
  if (facts.desktopApp) return "desktop-app";
  if (facts.appleMobile && !facts.installed) return "install-first";
  if (!facts.builtApp || !facts.hasServiceWorker || !facts.hasPushManager) return "unsupported";
  if (!facts.hasNotification) return "unsupported";
  if (facts.permission === "denied") return "blocked";
  return "ready";
}

export function supportText(support: PushSupport): string {
  if (support === "desktop-app") {
    return "The desktop app shows its own notifications on this computer while it runs.";
  }
  if (support === "install-first") {
    return "Add miko to your Home Screen from Safari's Share menu, then open it from there to turn on notifications.";
  }
  if (support === "blocked") {
    return "Notifications are blocked for miko. Allow them in this browser's site settings.";
  }
  if (support === "unsupported") return "This browser can't get notifications from miko.";
  return "Get a notification when a bot needs you, replies or posts a routine result while miko isn't open.";
}

export function statusText(support: PushSupport, subscribed: boolean | null): string {
  if (support !== "ready") return supportText(support);
  if (subscribed === null) return "Checking…";
  if (subscribed) {
    return "On. You get a notification when a bot needs you, replies or posts a routine result.";
  }
  return supportText(support);
}

export function decodeBase64Url(text: string): Uint8Array<ArrayBuffer> {
  const base64 = text.replaceAll("-", "+").replaceAll("_", "/");
  const padded = base64.padEnd(Math.ceil(base64.length / 4) * 4, "=");
  const binary = atob(padded);
  const bytes = new Uint8Array(new ArrayBuffer(binary.length));
  for (let index = 0; index < binary.length; index++) bytes[index] = binary.charCodeAt(index);
  return bytes;
}
