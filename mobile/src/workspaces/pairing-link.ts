export interface Invite {
  server: string;
  code: string;
}

const codePattern = /^[A-Za-z0-9_-]{16,}$/;
const tailnetSuffix = ".ts.net";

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

export function reachableFromApp(server: string): boolean {
  const address = parsed(server);
  if (address === null) return false;
  if (address.protocol === "https:") return true;
  return address.protocol === "http:" && address.hostname.endsWith(tailnetSuffix);
}

export function serverName(server: string): string {
  return parsed(server)?.hostname ?? server;
}
