export interface ScreenRequest {
  botId: string;
  ticket: string;
  control: boolean;
}

export function isScreenRequest(value: unknown): value is ScreenRequest {
  if (typeof value !== "object" || value === null) return false;
  if (!("botId" in value) || !("ticket" in value) || !("control" in value)) return false;
  return (
    typeof value.botId === "string" &&
    typeof value.ticket === "string" &&
    typeof value.control === "boolean"
  );
}

export function screenSocketUrl(protocol: string, host: string, botId: string): string {
  const scheme = protocol === "https:" ? "wss" : "ws";
  return `${scheme}://${host}/api/bots/${encodeURIComponent(botId)}/screen`;
}

export function screenProtocols(ticket: string): string[] {
  return ["binary", `miko-ticket.${ticket}`];
}
