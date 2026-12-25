import {
  isAboutResponse,
  isCLIStatus,
  isAgentAccount,
  isAuthSessionList,
  isAuthStatus,
  isPairingCode,
  isSharing,
  isPushKey,
  isPushTestResult,
  isComputer,
  isComputerList,
  isMachine,
  isMachineAccess,
  isMachineCheck,
  isMachineList,
  isRemovedImages,
  isScanMachineResponse,
  isStandaloneJoin,
  isPCJoin,
  isImageUpdate,
  isSetup,
  isUsage,
  isDollarSpending,
  isEndpointModelList,
  isModelEndpoint,
  isModelEndpointList,
  isModelProviderList,
  isConnectResponse,
  isConnectionDetails,
  isConnectionList,
  isServerCheck,
  isSignInState,
  isAttachment,
  isBot,
  isBotList,
  isHarnessCatalogList,
  isItem,
  isItemPage,
  isMe,
  isMemberList,
  isRoutineList,
  isTask,
  isTaskList,
  isWatcherList,
  isSection,
  isSectionList,
  isSession,
  isSessionList,
  isSecret,
  isVault,
  isBotPageList,
} from "~/api/guards";
import type {
  AboutResponse,
  AgentAccount,
  AnswerCardRequest,
  AnswerTakeoverRequest,
  ApproveSecretRequest,
  Attachment,
  AuthSession,
  AuthStatus,
  Bot,
  BotOrderRequest,
  BotPage,
  BrowserWindowRequest,
  CLIStatus,
  Computer,
  ConnectRequest,
  ConnectResponse,
  Connection,
  ConnectionDetails,
  CreateAgentAccountRequest,
  CreateBotRequest,
  CreateComputerRequest,
  CreateMachineRequest,
  CreateModelEndpointRequest,
  CreateSectionRequest,
  CreateStandaloneRequest,
  DollarSpending,
  EndpointModel,
  ErrorResponse,
  HarnessCatalog,
  HoldScreenRequest,
  ImageUpdate,
  Item,
  ItemPage,
  Machine,
  MachineAccess,
  MachineCheck,
  Me,
  Member,
  ModelEndpoint,
  ModelProvider,
  MoveBotRequest,
  PCJoin,
  PairingCode,
  Sharing,
  SharingRequest,
  PinEndpointModelRequest,
  PushKey,
  PushSubscription,
  PushTestResult,
  ReconnectRequest,
  RegisterPCRequest,
  Routine,
  RunCommandRequest,
  SaveSecretRequest,
  ScanMachineRequest,
  ScanMachineResponse,
  Secret,
  Section,
  SelectionRequest,
  SendMessageRequest,
  ServerCheck,
  Session,
  SetAlwaysAllowRequest,
  SetModelVisionRequest,
  SetToolRuleRequest,
  Setup,
  SignInState,
  StandaloneJoin,
  TakeoverState,
  Task,
  ToolRule,
  UpdateAgentAccountRequest,
  UpdateBotRequest,
  UpdateComputerRequest,
  UpdateMeRequest,
  UpdateMemberLimitsRequest,
  UpdateRoutineRequest,
  UpdateWatcherRequest,
  UpdateWorkspaceRequest,
  Usage,
  Vault,
  Watcher,
} from "~/api/types";
import { markSignedOut } from "~/state/auth-store";

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;

  constructor(status: number, message: string, code = "") {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }
}

function isErrorResponse(value: unknown): value is ErrorResponse {
  return typeof value === "object" && value !== null && "error" in value;
}

async function readError(response: Response): Promise<ApiError> {
  const fallback = `${response.status} ${response.statusText}`;
  try {
    const body: unknown = await response.json();
    if (!isErrorResponse(body) || typeof body.error !== "string") {
      return new ApiError(response.status, fallback);
    }
    return new ApiError(response.status, body.error, body.code ?? "");
  } catch {
    return new ApiError(response.status, fallback);
  }
}

async function send(path: string, init?: RequestInit): Promise<Response> {
  const response = await fetch(path, init);
  if (response.status === 401) markSignedOut();
  if (!response.ok) throw await readError(response);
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

export function describeError(error: unknown, fallback: string): string {
  if (error instanceof Error && error.message.length > 0) return error.message;
  return fallback;
}

export function listSessions(): Promise<Session[]> {
  return requestJson("/api/sessions", isSessionList);
}

export interface ItemPageRequest {
  before?: string;
  after?: string;
  around?: string;
}

export function listItems(sessionId: string, request: ItemPageRequest = {}): Promise<ItemPage> {
  const query = new URLSearchParams({ limit: "200" });
  if (request.before !== undefined) query.set("before", request.before);
  else if (request.after !== undefined) query.set("after", request.after);
  else if (request.around !== undefined) query.set("around", request.around);
  return requestJson(`${sessionPath(sessionId)}/items?${query.toString()}`, isItemPage);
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

export function messageFileUrl(sessionId: string, itemId: string, index: number): string {
  return `${sessionPath(sessionId)}/items/${encodeURIComponent(itemId)}/files/${index}`;
}

export function attachmentUrl(attachmentId: string): string {
  return `/api/attachments/${encodeURIComponent(attachmentId)}`;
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

export async function stopBackgroundCommand(sessionId: string, commandId: string): Promise<void> {
  await send(`${sessionPath(sessionId)}/background/${encodeURIComponent(commandId)}/stop`, {
    method: "POST",
  });
}

function botPath(botId: string): string {
  return `/api/bots/${encodeURIComponent(botId)}`;
}

export function botScreenUrl(botId: string): string {
  const protocol = location.protocol === "https:" ? "wss" : "ws";
  return `${protocol}://${location.host}${botPath(botId)}/screen`;
}

export function botBrowserUrl(botId: string): string {
  const protocol = location.protocol === "https:" ? "wss" : "ws";
  return `${protocol}://${location.host}${botPath(botId)}/browser`;
}

export async function startBotBrowser(botId: string): Promise<void> {
  await send(`${botPath(botId)}/browser/start`, { method: "POST" });
}

export async function setBotBrowserWindow(botId: string, visible: boolean): Promise<void> {
  const body: BrowserWindowRequest = { visible };
  await send(`${botPath(botId)}/browser/window`, jsonBody(body));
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

export function listBotPages(botId: string): Promise<BotPage[]> {
  return requestJson(`${botPath(botId)}/pages`, isBotPageList);
}

export function listTasks(botId: string): Promise<Task[]> {
  return requestJson(`${botPath(botId)}/tasks`, isTaskList);
}

export function createTask(botId: string, text: string, attachmentIds: string[]): Promise<Task> {
  const body: SendMessageRequest = { text, attachmentIds };
  return requestJson(`${botPath(botId)}/tasks`, isTask, jsonBody(body));
}

function taskPath(taskId: string): string {
  return `/api/tasks/${encodeURIComponent(taskId)}`;
}

export function openTaskThread(
  taskId: string,
  text: string,
  attachmentIds: string[],
): Promise<Task> {
  const body: SendMessageRequest = { text, attachmentIds };
  return requestJson(`${taskPath(taskId)}/thread`, isTask, jsonBody(body));
}

export async function finishTask(taskId: string): Promise<void> {
  await send(`${taskPath(taskId)}/finish`, { method: "POST" });
}

export async function reopenTask(taskId: string): Promise<void> {
  await send(`${taskPath(taskId)}/reopen`, { method: "POST" });
}

export async function stopTask(taskId: string): Promise<void> {
  await send(`${taskPath(taskId)}/stop`, { method: "POST" });
}

export function listWatchers(botId: string): Promise<Watcher[]> {
  return requestJson(`/api/bots/${encodeURIComponent(botId)}/watchers`, isWatcherList);
}

export async function setWatcherPaused(watcherId: string, paused: boolean): Promise<void> {
  const body: UpdateWatcherRequest = { paused };
  await send(`/api/watchers/${encodeURIComponent(watcherId)}`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
}

export async function deleteWatcher(watcherId: string): Promise<void> {
  await send(`/api/watchers/${encodeURIComponent(watcherId)}`, { method: "DELETE" });
}

export function listBots(): Promise<Bot[]> {
  return requestJson("/api/bots", isBotList);
}

export function createBot(request: CreateBotRequest): Promise<Bot> {
  return requestJson("/api/bots", isBot, jsonBody(request));
}

export async function createFirstBot(request: CreateBotRequest): Promise<Bot | null> {
  const response = await send("/api/bots/first", jsonBody(request));
  if (response.status === 204) return null;
  const body: unknown = await response.json();
  if (!isBot(body)) throw new ApiError(response.status, "Unexpected response from /api/bots/first");
  return body;
}

export function updateBot(botId: string, request: UpdateBotRequest): Promise<Bot> {
  return requestJson(botPath(botId), isBot, { ...jsonBody(request), method: "PATCH" });
}

export async function orderBots(order: BotOrderRequest): Promise<void> {
  await send("/api/bots/order", { ...jsonBody(order), method: "PUT" });
}

export async function deleteBot(botId: string): Promise<void> {
  await send(botPath(botId), { method: "DELETE" });
}

function sectionPath(sectionId: string): string {
  return `/api/sections/${encodeURIComponent(sectionId)}`;
}

export function listSections(): Promise<Section[]> {
  return requestJson("/api/sections", isSectionList);
}

export function createSection(name: string): Promise<Section> {
  const body: CreateSectionRequest = { name };
  return requestJson("/api/sections", isSection, jsonBody(body));
}

export function renameSection(sectionId: string, name: string): Promise<Section> {
  return requestJson(sectionPath(sectionId), isSection, { ...jsonBody({ name }), method: "PATCH" });
}

export async function deleteSection(sectionId: string): Promise<void> {
  await send(sectionPath(sectionId), { method: "DELETE" });
}

function connectionPath(connectionId: string): string {
  return `/api/connections/${encodeURIComponent(connectionId)}`;
}

function pageOrigin(): string {
  return window.location.origin;
}

export function listConnections(): Promise<Connection[]> {
  return requestJson("/api/connections", isConnectionList);
}

export function connectionDetails(connectionId: string): Promise<ConnectionDetails> {
  return requestJson(connectionPath(connectionId), isConnectionDetails);
}

export function checkServer(url: string): Promise<ServerCheck> {
  return requestJson("/api/connections/check", isServerCheck, jsonBody({ url }));
}

export function addConnection(url: string): Promise<ConnectResponse> {
  const body: ConnectRequest = { url, origin: pageOrigin() };
  return requestJson("/api/connections", isConnectResponse, jsonBody(body));
}

export async function removeConnection(connectionId: string): Promise<void> {
  await send(connectionPath(connectionId), { method: "DELETE" });
}

export function reconnectConnection(connectionId: string): Promise<ConnectResponse> {
  const body: ReconnectRequest = { origin: pageOrigin() };
  return requestJson(
    `${connectionPath(connectionId)}/reconnect`,
    isConnectResponse,
    jsonBody(body),
  );
}

export async function setToolRule(
  connectionId: string,
  tool: string,
  rule: ToolRule,
): Promise<void> {
  const body: SetToolRuleRequest = { rule };
  const path = `${connectionPath(connectionId)}/tools/${encodeURIComponent(tool)}`;
  await send(path, { ...jsonBody(body), method: "PUT" });
}

export async function setConnectionGrant(
  connectionId: string,
  botId: string,
  granted: boolean,
): Promise<void> {
  const path = `${connectionPath(connectionId)}/bots/${encodeURIComponent(botId)}`;
  await send(path, { method: granted ? "PUT" : "DELETE" });
}

function proposalPath(proposalId: string): string {
  return `/api/connection-proposals/${encodeURIComponent(proposalId)}`;
}

export function connectProposal(proposalId: string): Promise<ConnectResponse> {
  const body: ConnectRequest = { url: "", origin: pageOrigin() };
  return requestJson(`${proposalPath(proposalId)}/connect`, isConnectResponse, jsonBody(body));
}

export async function allowProposal(proposalId: string): Promise<void> {
  await send(`${proposalPath(proposalId)}/allow`, { method: "POST" });
}

export async function dismissProposal(proposalId: string): Promise<void> {
  await send(`${proposalPath(proposalId)}/dismiss`, { method: "POST" });
}

export async function dismissConnectionCard(itemId: string): Promise<void> {
  await send(`/api/connection-cards/${encodeURIComponent(itemId)}/dismiss`, { method: "POST" });
}

export function signInState(signInId: string): Promise<SignInState> {
  return requestJson(`/api/connections/sign-ins/${encodeURIComponent(signInId)}`, isSignInState);
}

export function aboutMiko(): Promise<AboutResponse> {
  return requestJson("/api/about", isAboutResponse);
}

function machinePath(machineId: string): string {
  return `/api/machines/${encodeURIComponent(machineId)}`;
}

function computerPath(computerId: string): string {
  return `/api/computers/${encodeURIComponent(computerId)}`;
}

export function listMachines(): Promise<Machine[]> {
  return requestJson("/api/machines", isMachineList);
}

export function machineAccess(): Promise<MachineAccess> {
  return requestJson("/api/machines/access", isMachineAccess);
}

export function scanMachine(host: string, port: number): Promise<ScanMachineResponse> {
  const body: ScanMachineRequest = { host, port };
  return requestJson("/api/machines/scan", isScanMachineResponse, jsonBody(body));
}

export function addMachine(request: CreateMachineRequest): Promise<Machine> {
  return requestJson("/api/machines", isMachine, jsonBody(request));
}

export async function removeMachine(machineId: string): Promise<void> {
  await send(machinePath(machineId), { method: "DELETE" });
}

export function checkMachine(machineId: string): Promise<MachineCheck> {
  return requestJson(`${machinePath(machineId)}/check`, isMachineCheck, { method: "POST" });
}

export async function removeUnusedImages(machineId: string): Promise<number> {
  const removed = await requestJson(
    `${machinePath(machineId)}/remove-unused-images`,
    isRemovedImages,
    {
      method: "POST",
    },
  );
  return removed.removed;
}

export function listComputers(): Promise<Computer[]> {
  return requestJson("/api/computers", isComputerList);
}

export function addComputer(request: CreateComputerRequest): Promise<Computer> {
  return requestJson("/api/computers", isComputer, jsonBody(request));
}

export function updateComputer(
  computerId: string,
  request: UpdateComputerRequest,
): Promise<Computer> {
  return requestJson(computerPath(computerId), isComputer, {
    ...jsonBody(request),
    method: "PATCH",
  });
}

export function renameComputer(computerId: string, name: string): Promise<Computer> {
  return requestJson(`${computerPath(computerId)}/name`, isComputer, {
    ...jsonBody({ name }),
    method: "PATCH",
  });
}

export interface RemoveComputerOptions {
  stopBots: boolean;
  force: boolean;
}

export async function removeComputer(
  computerId: string,
  options: RemoveComputerOptions,
): Promise<void> {
  const query = new URLSearchParams();
  if (options.stopBots) query.set("stopBots", "true");
  if (options.force) query.set("force", "true");
  const search = query.size > 0 ? `?${query.toString()}` : "";
  await send(`${computerPath(computerId)}${search}`, { method: "DELETE" });
}

export function registerPC(name: string): Promise<PCJoin> {
  const body: RegisterPCRequest = { name };
  return requestJson("/api/computers/pc", isPCJoin, jsonBody(body));
}

export function addStandalone(name: string): Promise<StandaloneJoin> {
  const body: CreateStandaloneRequest = { name };
  return requestJson("/api/computers/standalone", isStandaloneJoin, jsonBody(body));
}

export function newJoinToken(computerId: string): Promise<StandaloneJoin> {
  return requestJson(`${computerPath(computerId)}/join-token`, isStandaloneJoin, {
    method: "POST",
  });
}

export function imageUpdate(computerId: string): Promise<ImageUpdate> {
  return requestJson(`${computerPath(computerId)}/image-update`, isImageUpdate, { method: "POST" });
}

export async function releaseBotComputer(botId: string): Promise<void> {
  await send(`/api/bots/${encodeURIComponent(botId)}/computer`, { method: "DELETE" });
}

export async function approveComputerRequest(requestId: string): Promise<void> {
  await send(`/api/computer-requests/${encodeURIComponent(requestId)}/approve`, { method: "POST" });
}

export async function rejectComputerCard(itemId: string): Promise<void> {
  await send(`/api/computer-cards/${encodeURIComponent(itemId)}/reject`, { method: "POST" });
}

export async function rejectComputerRequest(requestId: string): Promise<void> {
  await send(`/api/computer-requests/${encodeURIComponent(requestId)}/reject`, { method: "POST" });
}

export async function moveBot(botId: string, computerId: string): Promise<void> {
  const body: MoveBotRequest = { computerId };
  await send(`/api/bots/${encodeURIComponent(botId)}/computer`, {
    ...jsonBody(body),
    method: "PUT",
  });
}

export async function dismissMove(botId: string): Promise<void> {
  await send(`/api/bots/${encodeURIComponent(botId)}/computer/move`, { method: "DELETE" });
}

export function getSetup(): Promise<Setup> {
  return requestJson("/api/setup", isSetup);
}

export function getCLIStatus(harnessId: string): Promise<CLIStatus> {
  return requestJson(`/api/harnesses/${encodeURIComponent(harnessId)}`, isCLIStatus);
}

export function getUsage(fresh: boolean): Promise<Usage> {
  return requestJson(fresh ? "/api/usage?fresh=1" : "/api/usage", isUsage);
}

export function getDollarSpending(harnessId: string): Promise<DollarSpending> {
  return requestJson(
    `/api/usage/dollars?harness=${encodeURIComponent(harnessId)}`,
    isDollarSpending,
  );
}

function modelEndpointPath(endpointId: string): string {
  return `/api/model-endpoints/${encodeURIComponent(endpointId)}`;
}

export function listModelProviders(): Promise<ModelProvider[]> {
  return requestJson("/api/model-providers", isModelProviderList);
}

export function listModelEndpoints(): Promise<ModelEndpoint[]> {
  return requestJson("/api/model-endpoints", isModelEndpointList);
}

export function addModelEndpoint(body: CreateModelEndpointRequest): Promise<ModelEndpoint> {
  return requestJson("/api/model-endpoints", isModelEndpoint, jsonBody(body));
}

export async function removeModelEndpoint(endpointId: string): Promise<void> {
  await send(modelEndpointPath(endpointId), { method: "DELETE" });
}

export function refreshModelEndpoint(endpointId: string): Promise<ModelEndpoint> {
  return requestJson(`${modelEndpointPath(endpointId)}/refresh`, isModelEndpoint, {
    method: "POST",
  });
}

export async function pinEndpointModel(
  endpointId: string,
  modelId: string,
  pinned: boolean,
): Promise<void> {
  const body: PinEndpointModelRequest = { modelId, pinned };
  await send(`${modelEndpointPath(endpointId)}/pins`, { ...jsonBody(body), method: "PUT" });
}

export async function setModelVision(
  endpointId: string,
  modelId: string,
  images: boolean,
): Promise<void> {
  const body: SetModelVisionRequest = { modelId, images };
  await send(`${modelEndpointPath(endpointId)}/vision`, { ...jsonBody(body), method: "PUT" });
}

export function listEndpointModels(): Promise<EndpointModel[]> {
  return requestJson("/api/endpoint-models", isEndpointModelList);
}

function agentAccountPath(accountId: string): string {
  return `/api/agent-accounts/${encodeURIComponent(accountId)}`;
}

export function addAgentAccount(label: string, key: string): Promise<AgentAccount> {
  const body: CreateAgentAccountRequest = { label, key };
  return requestJson("/api/agent-accounts", isAgentAccount, jsonBody(body));
}

export function reserveAgentAccount(accountId: string, reserved: boolean): Promise<AgentAccount> {
  const body: UpdateAgentAccountRequest = { reserved };
  return requestJson(agentAccountPath(accountId), isAgentAccount, {
    ...jsonBody(body),
    method: "PATCH",
  });
}

export async function removeAgentAccount(accountId: string): Promise<void> {
  await send(agentAccountPath(accountId), { method: "DELETE" });
}

export function readAuthStatus(): Promise<AuthStatus> {
  return requestJson("/api/auth/status", isAuthStatus);
}

export function pairThisDevice(code: string, name: string): Promise<AuthStatus> {
  return requestJson("/api/auth/pair", isAuthStatus, jsonBody({ code, name }));
}

export async function signOut(): Promise<void> {
  await send("/api/auth/sign-out", { method: "POST" });
}

export function listAuthSessions(): Promise<AuthSession[]> {
  return requestJson("/api/auth/sessions", isAuthSessionList);
}

export async function revokeAuthSession(sessionId: string): Promise<void> {
  await send(`/api/auth/sessions/${encodeURIComponent(sessionId)}`, { method: "DELETE" });
}

export function makePairingCode(): Promise<PairingCode> {
  return requestJson("/api/auth/pairing-codes", isPairingCode, { method: "POST" });
}

export function getSharing(): Promise<Sharing> {
  return requestJson("/api/sharing", isSharing);
}

export function setSharing(body: SharingRequest): Promise<Sharing> {
  return requestJson("/api/sharing", isSharing, { ...jsonBody(body), method: "PUT" });
}

export function getPushKey(): Promise<PushKey> {
  return requestJson("/api/push/key", isPushKey);
}

export async function savePushSubscription(subscription: PushSubscription): Promise<void> {
  await send("/api/push/subscriptions", jsonBody(subscription));
}

export async function removePushSubscription(endpoint: string): Promise<void> {
  await send("/api/push/subscriptions", { ...jsonBody({ endpoint }), method: "DELETE" });
}

export function sendTestPush(): Promise<PushTestResult> {
  return requestJson("/api/push/test", isPushTestResult, { method: "POST" });
}

export async function runMikoHere(): Promise<void> {
  await send("/api/desktop/run-here", { method: "POST" });
}

export async function retryDesktopServer(): Promise<void> {
  await send("/api/desktop/retry", { method: "POST" });
}

export async function connectToServer(link: string): Promise<void> {
  await send("/api/desktop/connect", jsonBody({ link }));
}

function memberPath(memberId: string): string {
  return `/api/members/${encodeURIComponent(memberId)}`;
}

export function getMe(): Promise<Me> {
  return requestJson("/api/me", isMe);
}

export function renameMe(name: string): Promise<Me> {
  const body: UpdateMeRequest = { name };
  return requestJson("/api/me", isMe, { ...jsonBody(body), method: "PATCH" });
}

export function renameWorkspace(name: string): Promise<Me> {
  const body: UpdateWorkspaceRequest = { name };
  return requestJson("/api/workspace", isMe, { ...jsonBody(body), method: "PATCH" });
}

export function listMembers(): Promise<Member[]> {
  return requestJson("/api/members", isMemberList);
}

export function makeInvite(): Promise<PairingCode> {
  return requestJson("/api/members/invites", isPairingCode, { method: "POST" });
}

export function makeSignInLink(memberId: string): Promise<PairingCode> {
  return requestJson(`${memberPath(memberId)}/sign-in-link`, isPairingCode, { method: "POST" });
}

export async function setMemberLimits(
  memberId: string,
  limits: UpdateMemberLimitsRequest,
): Promise<void> {
  await send(`${memberPath(memberId)}/limits`, { ...jsonBody(limits), method: "PUT" });
}

export function listMemberDevices(memberId: string): Promise<AuthSession[]> {
  return requestJson(`${memberPath(memberId)}/devices`, isAuthSessionList);
}

export async function removeMember(memberId: string): Promise<void> {
  await send(memberPath(memberId), { method: "DELETE" });
}

export function getVault(): Promise<Vault> {
  return requestJson("/api/vault", isVault);
}

export function saveSecret(request: SaveSecretRequest): Promise<Secret> {
  return requestJson("/api/vault/secrets", isSecret, jsonBody(request));
}

export async function deleteSecret(secretId: string): Promise<void> {
  await send(`/api/vault/secrets/${encodeURIComponent(secretId)}`, { method: "DELETE" });
}

export async function setAlwaysAllowSecrets(botId: string, alwaysAllow: boolean): Promise<void> {
  const body: SetAlwaysAllowRequest = { alwaysAllow };
  await send(`/api/vault/bots/${encodeURIComponent(botId)}`, { ...jsonBody(body), method: "PUT" });
}

function secretCardPath(itemId: string): string {
  return `/api/secret-cards/${encodeURIComponent(itemId)}`;
}

export async function approveSecretCard(itemId: string, always: boolean): Promise<void> {
  const body: ApproveSecretRequest = { always };
  await send(`${secretCardPath(itemId)}/approve`, jsonBody(body));
}

export async function rejectSecretCard(itemId: string): Promise<void> {
  await send(`${secretCardPath(itemId)}/reject`, { method: "POST" });
}

export async function saveSecretCard(itemId: string, request: SaveSecretRequest): Promise<void> {
  await send(`${secretCardPath(itemId)}/save`, jsonBody(request));
}
