import {
  isAboutResponse,
  isAgentAccount,
  isAuthSessionList,
  isCLIStatus,
  isComputer,
  isConnectResponse,
  isConnectionDetails,
  isConnectionList,
  isDollarSpending,
  isMachineCheck,
  isMachineList,
  isMe,
  isPairingCode,
  isServerCheck,
  isSecret,
  isSetup,
  isSignInState,
  isStandaloneJoin,
  isUsage,
} from "~/api/guards";
import type {
  AboutResponse,
  AgentAccount,
  AuthSession,
  CLIStatus,
  Computer,
  ConnectResponse,
  ConnectionDetails,
  CreateStandaloneRequest,
  DollarSpending,
  Machine,
  MachineCheck,
  Me,
  PairingCode,
  Secret,
  ServerCheck,
  Setup,
  SignInState,
  StandaloneJoin,
  ToolRule,
  Usage,
} from "~/api/types";

import {
  type Connection as WorkspaceConnection,
  jsonBody,
  requestJson,
  send,
} from "@/api/connection";

function computerPath(computerId: string): string {
  return `/api/computers/${encodeURIComponent(computerId)}`;
}

function connectionPath(connectionId: string): string {
  return `/api/connections/${encodeURIComponent(connectionId)}`;
}

function memberPath(memberId: string): string {
  return `/api/members/${encodeURIComponent(memberId)}`;
}

function machinePath(machineId: string): string {
  return `/api/machines/${encodeURIComponent(machineId)}`;
}

export function aboutMiko(connection: WorkspaceConnection): Promise<AboutResponse> {
  return requestJson(connection, "/api/about", isAboutResponse);
}

export function renameMe(connection: WorkspaceConnection, name: string): Promise<Me> {
  return requestJson(connection, "/api/me", isMe, jsonBody({ name }, "PATCH"));
}

export function renameWorkspace(connection: WorkspaceConnection, name: string): Promise<Me> {
  return requestJson(connection, "/api/workspace", isMe, jsonBody({ name }, "PATCH"));
}

export function listAuthSessions(connection: WorkspaceConnection): Promise<AuthSession[]> {
  return requestJson(connection, "/api/auth/sessions", isAuthSessionList);
}

export async function revokeAuthSession(
  connection: WorkspaceConnection,
  sessionId: string,
): Promise<void> {
  await send(connection, `/api/auth/sessions/${encodeURIComponent(sessionId)}`, {
    method: "DELETE",
  });
}

export function makePairingCode(connection: WorkspaceConnection): Promise<PairingCode> {
  return requestJson(connection, "/api/auth/pairing-codes", isPairingCode, { method: "POST" });
}

export function getDollarSpending(
  connection: WorkspaceConnection,
  harnessId: string,
): Promise<DollarSpending> {
  return requestJson(
    connection,
    `/api/usage/dollars?harness=${encodeURIComponent(harnessId)}`,
    isDollarSpending,
  );
}

export function listMachines(connection: WorkspaceConnection): Promise<Machine[]> {
  return requestJson(connection, "/api/machines", isMachineList);
}

export function addComputer(
  connection: WorkspaceConnection,
  request: { name: string; machineId: string; cpus: number; memoryMb: number },
): Promise<Computer> {
  return requestJson(connection, "/api/computers", isComputer, jsonBody(request));
}

export function addStandalone(
  connection: WorkspaceConnection,
  name: string,
): Promise<StandaloneJoin> {
  const request: CreateStandaloneRequest = { name };
  return requestJson(connection, "/api/computers/standalone", isStandaloneJoin, jsonBody(request));
}

export function updateComputer(
  connection: WorkspaceConnection,
  computerId: string,
  request: { cpus: number; memoryMb: number },
): Promise<Computer> {
  return requestJson(connection, computerPath(computerId), isComputer, jsonBody(request, "PATCH"));
}

export function renameComputer(
  connection: WorkspaceConnection,
  computerId: string,
  name: string,
): Promise<Computer> {
  return requestJson(
    connection,
    `${computerPath(computerId)}/name`,
    isComputer,
    jsonBody({ name }, "PATCH"),
  );
}

export async function removeComputer(
  connection: WorkspaceConnection,
  computerId: string,
  options: { stopBots: boolean; force: boolean },
): Promise<void> {
  const query = new URLSearchParams();
  if (options.stopBots) query.set("stopBots", "true");
  if (options.force) query.set("force", "true");
  const search = query.size === 0 ? "" : `?${query.toString()}`;
  await send(connection, `${computerPath(computerId)}${search}`, { method: "DELETE" });
}

export function checkMachine(
  connection: WorkspaceConnection,
  machineId: string,
): Promise<MachineCheck> {
  return requestJson(connection, `${machinePath(machineId)}/check`, isMachineCheck, {
    method: "POST",
  });
}

export async function removeUnusedImages(
  connection: WorkspaceConnection,
  machineId: string,
): Promise<void> {
  await send(connection, `${machinePath(machineId)}/remove-unused-images`, { method: "POST" });
}

export function makeInvite(connection: WorkspaceConnection): Promise<PairingCode> {
  return requestJson(connection, "/api/members/invites", isPairingCode, { method: "POST" });
}

export function makeSignInLink(
  connection: WorkspaceConnection,
  memberId: string,
): Promise<PairingCode> {
  return requestJson(connection, `${memberPath(memberId)}/sign-in-link`, isPairingCode, {
    method: "POST",
  });
}

export async function setMemberLimits(
  connection: WorkspaceConnection,
  memberId: string,
  limits: {
    spend: Record<string, number>;
    bots: number;
    cpus: number;
    memoryMb: number;
    computers: number;
    storageMb: number;
  },
): Promise<void> {
  await send(connection, `${memberPath(memberId)}/limits`, jsonBody(limits, "PUT"));
}

export function listMemberDevices(
  connection: WorkspaceConnection,
  memberId: string,
): Promise<AuthSession[]> {
  return requestJson(connection, `${memberPath(memberId)}/devices`, isAuthSessionList);
}

export async function removeMember(
  connection: WorkspaceConnection,
  memberId: string,
): Promise<void> {
  await send(connection, memberPath(memberId), { method: "DELETE" });
}

export function listConnections(connection: WorkspaceConnection) {
  return requestJson(connection, "/api/connections", isConnectionList);
}

export function connectionDetails(
  connection: WorkspaceConnection,
  connectionId: string,
): Promise<ConnectionDetails> {
  return requestJson(connection, connectionPath(connectionId), isConnectionDetails);
}

export function checkServer(connection: WorkspaceConnection, url: string): Promise<ServerCheck> {
  return requestJson(connection, "/api/connections/check", isServerCheck, jsonBody({ url }));
}

export function addConnection(
  connection: WorkspaceConnection,
  url: string,
  origin: string,
): Promise<ConnectResponse> {
  return requestJson(connection, "/api/connections", isConnectResponse, jsonBody({ url, origin }));
}

export function reconnectConnection(
  connection: WorkspaceConnection,
  connectionId: string,
  origin: string,
): Promise<ConnectResponse> {
  return requestJson(
    connection,
    `${connectionPath(connectionId)}/reconnect`,
    isConnectResponse,
    jsonBody({ origin }),
  );
}

export function signInState(
  connection: WorkspaceConnection,
  signInId: string,
): Promise<SignInState> {
  return requestJson(
    connection,
    `/api/connections/sign-ins/${encodeURIComponent(signInId)}`,
    isSignInState,
  );
}

export async function removeConnection(
  connection: WorkspaceConnection,
  connectionId: string,
): Promise<void> {
  await send(connection, connectionPath(connectionId), { method: "DELETE" });
}

export async function setConnectionGrant(
  connection: WorkspaceConnection,
  connectionId: string,
  botId: string,
  granted: boolean,
): Promise<void> {
  await send(connection, `${connectionPath(connectionId)}/bots/${encodeURIComponent(botId)}`, {
    method: granted ? "PUT" : "DELETE",
  });
}

export async function setToolRule(
  connection: WorkspaceConnection,
  connectionId: string,
  tool: string,
  rule: ToolRule,
): Promise<void> {
  await send(
    connection,
    `${connectionPath(connectionId)}/tools/${encodeURIComponent(tool)}`,
    jsonBody({ rule }, "PUT"),
  );
}

export function getSetup(connection: WorkspaceConnection): Promise<Setup> {
  return requestJson(connection, "/api/setup", isSetup);
}

export function getUsage(connection: WorkspaceConnection, fresh: boolean): Promise<Usage> {
  return requestJson(connection, fresh ? "/api/usage?fresh=1" : "/api/usage", isUsage);
}

export function getCLIStatus(
  connection: WorkspaceConnection,
  harnessId: string,
): Promise<CLIStatus> {
  return requestJson(connection, `/api/harnesses/${encodeURIComponent(harnessId)}`, isCLIStatus);
}

export function addAgentAccount(
  connection: WorkspaceConnection,
  label: string,
  key: string,
): Promise<AgentAccount> {
  return requestJson(connection, "/api/agent-accounts", isAgentAccount, jsonBody({ label, key }));
}

export async function removeAgentAccount(
  connection: WorkspaceConnection,
  accountId: string,
): Promise<void> {
  await send(connection, `/api/agent-accounts/${encodeURIComponent(accountId)}`, {
    method: "DELETE",
  });
}

export function saveSecret(
  connection: WorkspaceConnection,
  request: {
    name: string;
    fields: { name: string; file: boolean; value: string; keep: boolean }[];
  },
): Promise<Secret> {
  return requestJson(connection, "/api/vault/secrets", isSecret, jsonBody(request));
}

export async function deleteSecret(
  connection: WorkspaceConnection,
  secretId: string,
): Promise<void> {
  await send(connection, `/api/vault/secrets/${encodeURIComponent(secretId)}`, {
    method: "DELETE",
  });
}
