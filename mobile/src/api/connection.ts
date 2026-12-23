export interface Connection {
  server: string;
  token: string;
}

export class ApiError extends Error {
  status: number;

  constructor(status: number, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

function errorOf(body: unknown): string | null {
  if (typeof body !== "object" || body === null || !("error" in body)) return null;
  return typeof body.error === "string" ? body.error : null;
}

async function readErrorMessage(response: Response): Promise<string> {
  try {
    return errorOf(await response.json()) ?? `The server answered ${response.status}.`;
  } catch {
    return `The server answered ${response.status}.`;
  }
}

export async function send(
  connection: Connection,
  path: string,
  init: RequestInit = {},
): Promise<Response> {
  const headers = new Headers(init.headers);
  headers.set("Authorization", `Bearer ${connection.token}`);
  const response = await fetch(`${connection.server}${path}`, { ...init, headers });
  if (!response.ok) throw new ApiError(response.status, await readErrorMessage(response));
  return response;
}

export async function requestJson<Result>(
  connection: Connection,
  path: string,
  isExpected: (value: unknown) => value is Result,
  init?: RequestInit,
): Promise<Result> {
  const response = await send(connection, path, init);
  const body: unknown = await response.json();
  if (!isExpected(body)) throw new ApiError(response.status, `Unexpected answer from ${path}.`);
  return body;
}

export function jsonBody(body: unknown, method = "POST"): RequestInit {
  return {
    method,
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  };
}

export function describeError(error: unknown, fallback: string): string {
  if (error instanceof Error && error.message.length > 0) return error.message;
  return fallback;
}
