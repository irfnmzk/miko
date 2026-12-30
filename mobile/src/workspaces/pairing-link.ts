export interface Invite {
  server: string;
  code: string;
}

const codePattern = /^[A-Za-z0-9_-]{16,}$/;
const tailnetSuffix = ".ts.net";
const localHosts = new Set(["localhost", "127.0.0.1"]);

function parsed(text: string): URL | null {
  try {
    return new URL(text);
  } catch {
    return null;
  }
}

function isWebAddress(address: URL): boolean {
  return (address.protocol === "https:" || address.protocol === "http:") && address.host !== "";
}

export function serverOrigin(text: string): string | null {
  const address = parsed(text);
  return address !== null && isWebAddress(address) ? address.origin : null;
}

export function serverLocation(server: string): string {
  return serverOrigin(server) ?? "Location unavailable";
}

function serverOfLink(link: URL): string | null {
  if (link.protocol === "miko:") return serverOrigin(link.searchParams.get("server") ?? "");
  if (isWebAddress(link) && link.pathname === "/pair") return link.origin;
  return null;
}

export function inviteFrom(text: string): Invite | null {
  const link = parsed(text.trim());
  if (link === null) return null;
  const code = new URLSearchParams(link.hash.slice(1)).get("code") ?? "";
  if (!codePattern.test(code)) return null;
  const server = serverOfLink(link);
  return server === null ? null : { server, code };
}

function isPrivateLan(hostname: string): boolean {
  const parts = hostname.split(".").map(Number);
  if (
    parts.length !== 4 ||
    parts.some((part) => !Number.isInteger(part) || part < 0 || part > 255)
  ) {
    return false;
  }
  const [first, second] = parts;
  if (first === 10) return true;
  if (first === 192 && second === 168) return true;
  return first === 172 && second !== undefined && second >= 16 && second <= 31;
}

export function reachableFromApp(server: string, allowLocal: boolean): boolean {
  const address = parsed(server);
  if (address === null) return false;
  if (address.protocol === "https:") return true;
  if (address.protocol !== "http:") return false;
  if (address.hostname.endsWith(tailnetSuffix) || isPrivateLan(address.hostname)) return true;
  return allowLocal && localHosts.has(address.hostname);
}

export function serverName(server: string): string {
  return parsed(server)?.hostname ?? server;
}
