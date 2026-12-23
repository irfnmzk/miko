const codePattern = /^[A-Za-z0-9_-]{16,}$/;

export function pairingCodeFrom(text: string): string | null {
  const trimmed = text.trim();
  const marker = trimmed.indexOf("code=");
  const candidate = marker === -1 ? trimmed : trimmed.slice(marker + "code=".length);
  const code = candidate.split("&")[0] ?? "";
  return codePattern.test(code) ? code : null;
}

export function pairingLink(origin: string, code: string): string {
  return `${origin}/pair#code=${code}`;
}

export function appPairingLink(server: string, code: string): string {
  return `miko://pair?server=${encodeURIComponent(server)}#code=${code}`;
}

export function pairingExpiryText(expiresAt: string): string {
  const expiry = new Date(expiresAt);
  if (Number.isNaN(expiry.getTime())) return "Works once, for 10 minutes.";
  const time = expiry.toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" });
  return `Works once, until ${time}.`;
}

const browsers: [RegExp, string][] = [
  [/Edg\//, "Edge"],
  [/Firefox\//, "Firefox"],
  [/Chrome\//, "Chrome"],
  [/Safari\//, "Safari"],
];

const systems: [RegExp, string][] = [
  [/iPhone|iPad/, "iOS"],
  [/Android/, "Android"],
  [/Mac OS X|Macintosh/, "macOS"],
  [/Windows/, "Windows"],
  [/Linux/, "Linux"],
];

function firstMatch(text: string, patterns: [RegExp, string][]): string | null {
  return patterns.find(([pattern]) => pattern.test(text))?.[1] ?? null;
}

export function systemOf(userAgent: string): string | null {
  return firstMatch(userAgent, systems);
}

export function deviceName(userAgent: string, desktopApp: boolean): string {
  const system = firstMatch(userAgent, systems);
  const program = desktopApp ? "miko desktop" : (firstMatch(userAgent, browsers) ?? "Browser");
  return system === null ? program : `${program} on ${system}`;
}
