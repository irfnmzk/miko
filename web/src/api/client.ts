import {
  isFolderListing,
  isItem,
  isItemList,
  isProject,
  isProjectList,
  isSession,
  isSessionDiff,
  isSessionList,
} from "~/api/guards";
import type {
  AddProjectRequest,
  CreateSessionRequest,
  ErrorResponse,
  FolderListing,
  Item,
  Project,
  SendMessageRequest,
  Session,
  SessionDiff,
} from "~/api/types";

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

async function send(path: string, init?: RequestInit): Promise<Response> {
  const response = await fetch(path, init);
  if (!response.ok) {
    throw new ApiError(response.status, await readErrorMessage(response));
  }
  return response;
}

async function requestJson<Result>(
  path: string,
  isExpected: (value: unknown) => value is Result,
  init?: RequestInit,
): Promise<Result> {
  const response = await send(path, init);
  const body: unknown = await response.json();
  if (!isExpected(body)) {
    throw new ApiError(response.status, `Unexpected response from ${path}`);
  }
  return body;
}

function jsonBody(body: unknown): RequestInit {
  return {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  };
}

function sessionPath(sessionId: string): string {
  return `/api/sessions/${encodeURIComponent(sessionId)}`;
}

function projectPath(projectId: string): string {
  return `/api/projects/${encodeURIComponent(projectId)}`;
}

export function describeError(error: unknown, fallback: string): string {
  if (error instanceof Error && error.message.length > 0) return error.message;
  return fallback;
}

export function listSessions(): Promise<Session[]> {
  return requestJson("/api/sessions", isSessionList);
}

export function createSession(request: CreateSessionRequest): Promise<Session> {
  return requestJson("/api/sessions", isSession, jsonBody(request));
}

export function listItems(sessionId: string): Promise<Item[]> {
  return requestJson(`${sessionPath(sessionId)}/items`, isItemList);
}

export function sendMessage(sessionId: string, text: string): Promise<Item> {
  const body: SendMessageRequest = { text };
  return requestJson(`${sessionPath(sessionId)}/messages`, isItem, jsonBody(body));
}

export function getSessionDiff(sessionId: string, scope: string): Promise<SessionDiff> {
  return requestJson(
    `${sessionPath(sessionId)}/diff?scope=${encodeURIComponent(scope)}`,
    isSessionDiff,
  );
}

export async function cancelTurn(sessionId: string): Promise<void> {
  await send(`${sessionPath(sessionId)}/cancel`, { method: "POST" });
}

export function listProjects(): Promise<Project[]> {
  return requestJson("/api/projects", isProjectList);
}

export function addProject(path: string): Promise<Project> {
  const body: AddProjectRequest = { path };
  return requestJson("/api/projects", isProject, jsonBody(body));
}

export async function removeProject(projectId: string): Promise<void> {
  await send(projectPath(projectId), { method: "DELETE" });
}

export function initializeProjectGit(projectId: string): Promise<Project> {
  return requestJson(`${projectPath(projectId)}/git-init`, isProject, { method: "POST" });
}

export function listFolders(path: string): Promise<FolderListing> {
  return requestJson(`/api/folders?path=${encodeURIComponent(path)}`, isFolderListing);
}
