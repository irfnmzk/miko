import {
  isAttachment,
  isBot,
  isBotList,
  isBotPageList,
  isComputerList,
  isHarnessCatalogList,
  isItem,
  isItemPage,
  isMe,
  isMemberList,
  isRoutineList,
  isScreenTicket,
  isSecretUsePage,
  isSession,
  isSectionList,
  isSessionList,
  isTask,
  isTaskList,
  isVault,
  isWatcherList,
} from "~/api/guards";
import type {
  AnswerCardRequest,
  Attachment,
  Bot,
  BotOrderRequest,
  BotPage,
  Computer,
  CreateBotRequest,
  HarnessCatalog,
  Item,
  ItemPage,
  Me,
  Member,
  Routine,
  SecretUsePage,
  Section,
  SelectionRequest,
  SendMessageRequest,
  Session,
  Task,
  UpdateBotRequest,
  Vault,
  Watcher,
} from "~/api/types";

import { type Connection, jsonBody, requestJson, send } from "@/api/connection";

function sessionPath(sessionId: string): string {
  return `/api/sessions/${encodeURIComponent(sessionId)}`;
}

function botPath(botId: string): string {
  return `/api/bots/${encodeURIComponent(botId)}`;
}

function taskPath(taskId: string): string {
  return `/api/tasks/${encodeURIComponent(taskId)}`;
}

export function listBots(connection: Connection): Promise<Bot[]> {
  return requestJson(connection, "/api/bots", isBotList);
}

export function createBot(connection: Connection, request: CreateBotRequest): Promise<Bot> {
  return requestJson(connection, "/api/bots", isBot, jsonBody(request));
}

export function updateBot(
  connection: Connection,
  botId: string,
  request: UpdateBotRequest,
): Promise<Bot> {
  return requestJson(connection, botPath(botId), isBot, jsonBody(request, "PATCH"));
}

export async function orderBots(connection: Connection, order: BotOrderRequest): Promise<void> {
  await send(connection, "/api/bots/order", jsonBody(order, "PUT"));
}

export async function deleteBot(connection: Connection, botId: string): Promise<void> {
  await send(connection, botPath(botId), { method: "DELETE" });
}

export function listMembers(connection: Connection): Promise<Member[]> {
  return requestJson(connection, "/api/members", isMemberList);
}

export function getVault(connection: Connection): Promise<Vault> {
  return requestJson(connection, "/api/vault?activityLimit=5", isVault);
}

export function listVaultActivity(connection: Connection, before: string): Promise<SecretUsePage> {
  const query = new URLSearchParams({ before });
  return requestJson(connection, `/api/vault/activity?${query.toString()}`, isSecretUsePage);
}

export async function setAlwaysAllowSecrets(
  connection: Connection,
  botId: string,
  alwaysAllow: boolean,
): Promise<void> {
  await send(
    connection,
    `/api/vault/bots/${encodeURIComponent(botId)}`,
    jsonBody({ alwaysAllow }, "PUT"),
  );
}

export function getMe(connection: Connection): Promise<Me> {
  return requestJson(connection, "/api/me", isMe);
}

export function listSections(connection: Connection): Promise<Section[]> {
  return requestJson(connection, "/api/sections", isSectionList);
}

export function listHarnesses(connection: Connection): Promise<HarnessCatalog[]> {
  return requestJson(connection, "/api/harnesses", isHarnessCatalogList);
}

export function listComputers(connection: Connection): Promise<Computer[]> {
  return requestJson(connection, "/api/computers", isComputerList);
}

export function setSessionSelection(
  connection: Connection,
  sessionId: string,
  selection: SelectionRequest,
): Promise<Session> {
  return requestJson(
    connection,
    `${sessionPath(sessionId)}/selection`,
    isSession,
    jsonBody(selection, "PUT"),
  );
}

export async function moveBot(
  connection: Connection,
  botId: string,
  computerId: string,
): Promise<void> {
  await send(connection, `${botPath(botId)}/computer`, jsonBody({ computerId }, "PUT"));
}

export async function releaseComputer(connection: Connection, botId: string): Promise<void> {
  await send(connection, `${botPath(botId)}/computer`, { method: "DELETE" });
}

export async function dismissMove(connection: Connection, botId: string): Promise<void> {
  await send(connection, `${botPath(botId)}/computer/move`, { method: "DELETE" });
}

export function listSessions(connection: Connection): Promise<Session[]> {
  return requestJson(connection, "/api/sessions", isSessionList);
}

export interface ItemPageRequest {
  before?: string;
  after?: string;
  around?: string;
}

export function listItems(
  connection: Connection,
  sessionId: string,
  request: ItemPageRequest = {},
): Promise<ItemPage> {
  const query = new URLSearchParams({ limit: "200" });
  if (request.before !== undefined) query.set("before", request.before);
  else if (request.after !== undefined) query.set("after", request.after);
  else if (request.around !== undefined) query.set("around", request.around);
  return requestJson(connection, `${sessionPath(sessionId)}/items?${query.toString()}`, isItemPage);
}

export function sendMessage(
  connection: Connection,
  sessionId: string,
  text: string,
  attachmentIds: string[],
): Promise<Item> {
  const body: SendMessageRequest = { text, attachmentIds };
  return requestJson(connection, `${sessionPath(sessionId)}/messages`, isItem, jsonBody(body));
}

export async function stopBackgroundCommand(
  connection: Connection,
  sessionId: string,
  commandId: string,
): Promise<void> {
  const path = `${sessionPath(sessionId)}/background/${encodeURIComponent(commandId)}/stop`;
  await send(connection, path, { method: "POST" });
}

export async function cancelTurn(connection: Connection, sessionId: string): Promise<void> {
  await send(connection, `${sessionPath(sessionId)}/cancel`, { method: "POST" });
}

export function answerCard(
  connection: Connection,
  sessionId: string,
  itemId: string,
  answer: string,
): Promise<Item> {
  const body: AnswerCardRequest = { answer };
  const path = `${sessionPath(sessionId)}/cards/${encodeURIComponent(itemId)}`;
  return requestJson(connection, path, isItem, jsonBody(body));
}

export function listTasks(connection: Connection, botId: string): Promise<Task[]> {
  return requestJson(connection, `${botPath(botId)}/tasks`, isTaskList);
}

export function openTaskThread(
  connection: Connection,
  taskId: string,
  text: string,
): Promise<Task> {
  const body: SendMessageRequest = { text, attachmentIds: [] };
  return requestJson(connection, `${taskPath(taskId)}/thread`, isTask, jsonBody(body));
}

export async function finishTask(connection: Connection, taskId: string): Promise<void> {
  await send(connection, `${taskPath(taskId)}/finish`, { method: "POST" });
}

export async function reopenTask(connection: Connection, taskId: string): Promise<void> {
  await send(connection, `${taskPath(taskId)}/reopen`, { method: "POST" });
}

export interface PickedFile {
  uri: string;
  name: string;
  mimeType: string;
}

export async function uploadAttachment(
  connection: Connection,
  file: PickedFile,
): Promise<Attachment> {
  const content = await (await fetch(file.uri)).blob();
  const path = `/api/attachments?name=${encodeURIComponent(file.name)}`;
  return requestJson(connection, path, isAttachment, {
    method: "POST",
    headers: { "Content-Type": file.mimeType || "application/octet-stream" },
    body: content,
  });
}

export function messageFileUrl(
  connection: Connection,
  sessionId: string,
  itemId: string,
  index: number,
): string {
  return `${connection.server}${sessionPath(sessionId)}/items/${encodeURIComponent(itemId)}/files/${index}`;
}

export function rawFileUrl(
  connection: Connection,
  sessionId: string,
  path: string,
  query: Record<string, string> = {},
): string {
  const encoded = path.split("/").map(encodeURIComponent).join("/");
  const search = new URLSearchParams(query).toString();
  return `${connection.server}${sessionPath(sessionId)}/raw/${encoded}${search ? `?${search}` : ""}`;
}

export function attachmentUrl(connection: Connection, attachmentId: string): string {
  return `${connection.server}/api/attachments/${encodeURIComponent(attachmentId)}`;
}

export async function answerTakeover(
  connection: Connection,
  sessionId: string,
  itemId: string,
  answer: string,
): Promise<void> {
  const path = `${sessionPath(sessionId)}/takeovers/${encodeURIComponent(itemId)}`;
  await send(connection, path, jsonBody({ answer }));
}

export async function newScreenTicket(connection: Connection, botId: string): Promise<string> {
  const ticket = await requestJson(connection, `${botPath(botId)}/screen-ticket`, isScreenTicket, {
    method: "POST",
  });
  return ticket.ticket;
}

export async function wakeComputer(connection: Connection, botId: string): Promise<void> {
  await send(connection, `${botPath(botId)}/computer/wake`, { method: "POST" });
}

export async function holdScreen(
  connection: Connection,
  botId: string,
  held: boolean,
): Promise<void> {
  await send(connection, `${botPath(botId)}/screen-control`, jsonBody({ held }, "PUT"));
}

export function listRoutines(connection: Connection, botId: string): Promise<Routine[]> {
  return requestJson(connection, `${botPath(botId)}/routines`, isRoutineList);
}

export async function setRoutinePaused(
  connection: Connection,
  routineId: string,
  paused: boolean,
): Promise<void> {
  await send(
    connection,
    `/api/routines/${encodeURIComponent(routineId)}`,
    jsonBody({ paused }, "PATCH"),
  );
}

export async function runRoutineNow(connection: Connection, routineId: string): Promise<void> {
  await send(connection, `/api/routines/${encodeURIComponent(routineId)}/run`, { method: "POST" });
}

export async function deleteRoutine(connection: Connection, routineId: string): Promise<void> {
  await send(connection, `/api/routines/${encodeURIComponent(routineId)}`, { method: "DELETE" });
}

export function listWatchers(connection: Connection, botId: string): Promise<Watcher[]> {
  return requestJson(connection, `${botPath(botId)}/watchers`, isWatcherList);
}

export async function setWatcherPaused(
  connection: Connection,
  watcherId: string,
  paused: boolean,
): Promise<void> {
  await send(
    connection,
    `/api/watchers/${encodeURIComponent(watcherId)}`,
    jsonBody({ paused }, "PATCH"),
  );
}

export async function deleteWatcher(connection: Connection, watcherId: string): Promise<void> {
  await send(connection, `/api/watchers/${encodeURIComponent(watcherId)}`, { method: "DELETE" });
}

export function listBotPages(connection: Connection, botId: string): Promise<BotPage[]> {
  return requestJson(connection, `${botPath(botId)}/pages`, isBotPageList);
}
