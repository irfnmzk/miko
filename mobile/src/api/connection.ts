export interface Connection {
  server: string;
  token: string;
}

export class ApiError extends Error {
  status: number;
  code: string;

  constructor(status: number, message: string, code = "") {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }
}

interface ServerError {
  message: string;
  code: string;
}

function errorOf(body: unknown): ServerError | null {
  if (typeof body !== "object" || body === null || !("error" in body)) return null;
  if (typeof body.error !== "string") return null;
  const code = "code" in body && typeof body.code === "string" ? body.code : "";
  return { message: body.error, code };
}

async function readError(response: Response): Promise<ServerError> {
  try {
    return (
      errorOf(await response.json()) ?? {
        message: `The server answered ${response.status}.`,
        code: "",
      }
    );
  } catch {
    return { message: `The server answered ${response.status}.`, code: "" };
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
  if (!response.ok) {
    const error = await readError(response);
    throw new ApiError(response.status, error.message, error.code);
  }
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
