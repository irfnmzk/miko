interface HeaderSocketConstructor {
  new (
    url: string,
    protocols: string[] | null,
    options: { headers: Record<string, string> },
  ): WebSocket;
}

function isHeaderSocketConstructor(value: unknown): value is HeaderSocketConstructor {
  return typeof value === "function";
}

export function openHeaderSocket(url: string, headers: Record<string, string>): WebSocket {
  const native: unknown = globalThis.WebSocket;
  if (!isHeaderSocketConstructor(native)) throw new Error("This phone has no WebSocket.");
  return new native(url, null, { headers });
}
