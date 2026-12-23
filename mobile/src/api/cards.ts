import type { ApproveSecretRequest } from "~/api/types";

import { type Connection, jsonBody, send } from "@/api/connection";

function computerRequestPath(requestId: string): string {
  return `/api/computer-requests/${encodeURIComponent(requestId)}`;
}

function secretCardPath(itemId: string): string {
  return `/api/secret-cards/${encodeURIComponent(itemId)}`;
}

export async function approveComputerRequest(
  connection: Connection,
  requestId: string,
): Promise<void> {
  await send(connection, `${computerRequestPath(requestId)}/approve`, { method: "POST" });
}

export async function rejectComputerRequest(
  connection: Connection,
  requestId: string,
): Promise<void> {
  await send(connection, `${computerRequestPath(requestId)}/reject`, { method: "POST" });
}

export async function approveSecretCard(
  connection: Connection,
  itemId: string,
  always: boolean,
): Promise<void> {
  const body: ApproveSecretRequest = { always };
  await send(connection, `${secretCardPath(itemId)}/approve`, jsonBody(body));
}

export async function rejectSecretCard(connection: Connection, itemId: string): Promise<void> {
  await send(connection, `${secretCardPath(itemId)}/reject`, { method: "POST" });
}
