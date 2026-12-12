import { isMessage, isMessageList, isSession, isSessionList } from "~/api/guards";
import type { ErrorResponse, Message, SendMessageRequest, Session } from "~/api/types";

export class ApiError extends Error {
  readonly status: number;

  constructor(status: number, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

function isErrorResponse(value: unknown): value is ErrorResponse {
  return typeof value === "object" && value !== null && "error" in value;
}

async function readErrorMessage(response: Response): Promise<string> {
  const fallback = `${response.status} ${response.statusText}`;
  try {
    const body: unknown = await response.json();
    return isErrorResponse(body) && typeof body.error === "string" ? body.error : fallback;
  } catch {
    return fallback;
  }
}

async function requestJson<Result>(
  path: string,
  isExpected: (value: unknown) => value is Result,
  init?: RequestInit,
): Promise<Result> {
  const response = await fetch(path, init);
  if (!response.ok) {
    throw new ApiError(response.status, await readErrorMessage(response));
  }
  const body: unknown = await response.json();
  if (!isExpected(body)) {
    throw new ApiError(response.status, `Unexpected response from ${path}`);
  }
  return body;
}

function messagesPath(sessionId: string): string {
  return `/api/sessions/${encodeURIComponent(sessionId)}/messages`;
}

export function listSessions(): Promise<Session[]> {
  return requestJson("/api/sessions", isSessionList);
}

export function createSession(): Promise<Session> {
  return requestJson("/api/sessions", isSession, { method: "POST" });
}

export function listMessages(sessionId: string): Promise<Message[]> {
  return requestJson(messagesPath(sessionId), isMessageList);
}

export function sendMessage(sessionId: string, text: string): Promise<Message> {
  const body: SendMessageRequest = { text };
  return requestJson(messagesPath(sessionId), isMessage, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
}
