import {
  isAttachment,
  isBot,
  isBotList,
  isFileContent,
  isFileIndex,
  isFileListing,
  isFolderListing,
  isGroup,
  isGroupList,
  isHarnessCatalogList,
  isItem,
  isItemList,
  isProject,
  isProjectList,
  isRoutineList,
  isSaveFileConflict,
  isSession,
  isSessionDiff,
  isSessionList,
  isTerminal,
  isTerminalList,
} from "~/api/guards";
import type {
  AddProjectRequest,
  AnswerCardRequest,
  AnswerTakeoverRequest,
  Attachment,
  Bot,
  CreateBotRequest,
  CreateGroupRequest,
  CreateSessionRequest,
  ErrorResponse,
  FileContent,
  FileIndex,
  FileListing,
  FolderListing,
  Group,
  HarnessCatalog,
  HoldScreenRequest,
  Item,
  Project,
  SaveFileRequest,
  RunCommandRequest,
  SelectionRequest,
  SendMessageRequest,
  Session,
  OpenTerminalRequest,
  SessionDiff,
  TakeoverState,
  Terminal,
  UpdateBotRequest,
  UpdateGroupRequest,
  Routine,
  UpdateRoutineRequest,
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

export function sendMessage(
  sessionId: string,
  text: string,
  attachmentIds: string[] = [],
): Promise<Item> {
  const body: SendMessageRequest = { text, attachmentIds };
  return requestJson(`${sessionPath(sessionId)}/messages`, isItem, jsonBody(body));
}

export interface AttachmentUploadOptions {
  signal: AbortSignal;
  onProgress: (fraction: number) => void;
}

function readUploadResponse(request: XMLHttpRequest): Attachment {
  let body: unknown = null;
  try {
    body = JSON.parse(request.responseText);
  } catch {
    body = null;
  }
  if (request.status < 200 || request.status >= 300) {
    const message = isErrorResponse(body) && typeof body.error === "string" ? body.error : null;
    throw new ApiError(request.status, message ?? `${request.status} ${request.statusText}`);
  }
  if (!isAttachment(body)) throw new ApiError(request.status, "Unexpected upload response");
  return body;
}

export function uploadAttachment(
  file: File,
  options: AttachmentUploadOptions,
): Promise<Attachment> {
  return new Promise((resolve, reject) => {
    const request = new XMLHttpRequest();
    request.open("POST", `/api/attachments?name=${encodeURIComponent(file.name)}`);
    request.setRequestHeader("Content-Type", file.type || "application/octet-stream");
    request.upload.addEventListener("progress", (event) => {
      if (event.lengthComputable) options.onProgress(event.loaded / event.total);
    });
    request.addEventListener("load", () => {
      try {
        resolve(readUploadResponse(request));
      } catch (error) {
        reject(error);
      }
    });
    request.addEventListener("error", () => reject(new Error(`Could not upload ${file.name}.`)));
    request.addEventListener("abort", () =>
      reject(new DOMException("Upload cancelled", "AbortError")),
    );
    options.signal.addEventListener("abort", () => request.abort(), { once: true });
    request.send(file);
  });
}

export function listHarnesses(): Promise<HarnessCatalog[]> {
  return requestJson("/api/harnesses", isHarnessCatalogList);
}

export function setSessionSelection(
  sessionId: string,
  selection: SelectionRequest,
): Promise<Session> {
  return requestJson(`${sessionPath(sessionId)}/selection`, isSession, {
    ...jsonBody(selection),
    method: "PUT",
  });
}

export async function runSessionCommand(sessionId: string, name: string): Promise<void> {
  const body: RunCommandRequest = { name };
  await send(`${sessionPath(sessionId)}/commands`, jsonBody(body));
}

export function attachmentUrl(attachmentId: string): string {
  return `/api/attachments/${encodeURIComponent(attachmentId)}`;
}

export function getSessionDiff(sessionId: string, scope: string): Promise<SessionDiff> {
  return requestJson(
    `${sessionPath(sessionId)}/diff?scope=${encodeURIComponent(scope)}`,
    isSessionDiff,
  );
}

export function answerCard(sessionId: string, itemId: string, answer: string): Promise<Item> {
  const body: AnswerCardRequest = { answer };
  return requestJson(
    `${sessionPath(sessionId)}/cards/${encodeURIComponent(itemId)}`,
    isItem,
    jsonBody(body),
  );
}

export async function answerTakeover(
  sessionId: string,
  itemId: string,
  answer: TakeoverState,
): Promise<void> {
  const body: AnswerTakeoverRequest = { answer };
  await send(`${sessionPath(sessionId)}/takeovers/${encodeURIComponent(itemId)}`, jsonBody(body));
}

export async function wakeBotComputer(botId: string): Promise<void> {
  await send(`/api/bots/${encodeURIComponent(botId)}/computer/wake`, { method: "POST" });
}

export async function holdBotScreen(botId: string, held: boolean): Promise<void> {
  const body: HoldScreenRequest = { held };
  await send(`/api/bots/${encodeURIComponent(botId)}/screen-control`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
    keepalive: true,
  });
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

function sessionFilePath(sessionId: string, route: string, path: string): string {
  return `${sessionPath(sessionId)}/${route}?path=${encodeURIComponent(path)}`;
}

export function listFiles(sessionId: string, path: string): Promise<FileListing> {
  return requestJson(sessionFilePath(sessionId, "files", path), isFileListing);
}

export function readFile(sessionId: string, path: string): Promise<FileContent> {
  return requestJson(sessionFilePath(sessionId, "file", path), isFileContent);
}

export function getFileIndex(sessionId: string): Promise<FileIndex> {
  return requestJson(`${sessionPath(sessionId)}/file-index`, isFileIndex);
}

export type SaveFileResult =
  | { kind: "saved"; file: FileContent }
  | { kind: "conflict"; current: FileContent };

async function readConflict(response: Response): Promise<SaveFileResult> {
  const body: unknown = await response.json();
  if (!isSaveFileConflict(body)) {
    throw new ApiError(response.status, "Unexpected conflict response");
  }
  return { kind: "conflict", current: body.current };
}

export async function saveFile(
  sessionId: string,
  path: string,
  request: SaveFileRequest,
): Promise<SaveFileResult> {
  const response = await fetch(sessionFilePath(sessionId, "file", path), {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(request),
  });
  if (response.status === 409) return readConflict(response);
  if (!response.ok) throw new ApiError(response.status, await readErrorMessage(response));
  const body: unknown = await response.json();
  if (!isFileContent(body)) throw new ApiError(response.status, "Unexpected save response");
  return { kind: "saved", file: body };
}

function terminalPath(terminalId: string): string {
  return `/api/terminals/${encodeURIComponent(terminalId)}`;
}

export function listTerminals(sessionId: string): Promise<Terminal[]> {
  return requestJson(`${sessionPath(sessionId)}/terminals`, isTerminalList);
}

export function openTerminal(sessionId: string, request: OpenTerminalRequest): Promise<Terminal> {
  return requestJson(`${sessionPath(sessionId)}/terminals`, isTerminal, jsonBody(request));
}

export async function closeTerminal(terminalId: string): Promise<void> {
  await send(terminalPath(terminalId), { method: "DELETE" });
}

export function terminalStreamUrl(terminalId: string): string {
  const protocol = location.protocol === "https:" ? "wss" : "ws";
  return `${protocol}://${location.host}${terminalPath(terminalId)}/stream`;
}

function botPath(botId: string): string {
  return `/api/bots/${encodeURIComponent(botId)}`;
}

export function botScreenUrl(botId: string): string {
  const protocol = location.protocol === "https:" ? "wss" : "ws";
  return `${protocol}://${location.host}${botPath(botId)}/screen`;
}

export function listRoutines(botId: string): Promise<Routine[]> {
  return requestJson(`/api/bots/${encodeURIComponent(botId)}/routines`, isRoutineList);
}

export async function setRoutinePaused(routineId: string, paused: boolean): Promise<void> {
  const body: UpdateRoutineRequest = { paused };
  await send(`/api/routines/${encodeURIComponent(routineId)}`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
}

export async function runRoutineNow(routineId: string): Promise<void> {
  await send(`/api/routines/${encodeURIComponent(routineId)}/run`, { method: "POST" });
}

export async function deleteRoutine(routineId: string): Promise<void> {
  await send(`/api/routines/${encodeURIComponent(routineId)}`, { method: "DELETE" });
}

export function listBots(): Promise<Bot[]> {
  return requestJson("/api/bots", isBotList);
}

export function createBot(request: CreateBotRequest): Promise<Bot> {
  return requestJson("/api/bots", isBot, jsonBody(request));
}

export function updateBot(botId: string, request: UpdateBotRequest): Promise<Bot> {
  return requestJson(botPath(botId), isBot, { ...jsonBody(request), method: "PATCH" });
}

export async function deleteBot(botId: string): Promise<void> {
  await send(botPath(botId), { method: "DELETE" });
}

function groupPath(groupId: string): string {
  return `/api/groups/${encodeURIComponent(groupId)}`;
}

export function listGroups(): Promise<Group[]> {
  return requestJson("/api/groups", isGroupList);
}

export function createGroup(request: CreateGroupRequest): Promise<Group> {
  return requestJson("/api/groups", isGroup, jsonBody(request));
}

export function updateGroup(groupId: string, request: UpdateGroupRequest): Promise<Group> {
  return requestJson(groupPath(groupId), isGroup, { ...jsonBody(request), method: "PATCH" });
}

export async function deleteGroup(groupId: string): Promise<void> {
  await send(groupPath(groupId), { method: "DELETE" });
}

export function sendGroupMessage(
  groupId: string,
  text: string,
  attachmentIds: string[] = [],
): Promise<Item> {
  const body: SendMessageRequest = { text, attachmentIds };
  return requestJson(`${groupPath(groupId)}/messages`, isItem, jsonBody(body));
}
