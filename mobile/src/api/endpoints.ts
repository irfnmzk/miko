import {
  isAttachment,
  isBotList,
  isItem,
  isItemList,
  isScreenTicket,
  isSessionList,
  isTask,
  isTaskList,
} from "~/api/guards";
import type {
  AnswerCardRequest,
  Attachment,
  Bot,
  Item,
  SendMessageRequest,
  Session,
  Task,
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

export function listSessions(connection: Connection): Promise<Session[]> {
  return requestJson(connection, "/api/sessions", isSessionList);
}

export function listItems(connection: Connection, sessionId: string): Promise<Item[]> {
  return requestJson(connection, `${sessionPath(sessionId)}/items`, isItemList);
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
