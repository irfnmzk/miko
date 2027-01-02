import { create } from "zustand";

import type { Connection } from "@/api/connection";
import { clearVaultActivity } from "@/settings/vault-activity-store";
import { deleteSecret, readSecret, writeSecret } from "@/workspaces/secret-storage";
import { serverName } from "@/workspaces/pairing-link";

export interface Workspace {
  server: string;
  name: string;
}

interface WorkspacesState {
  loaded: boolean;
  workspaces: Workspace[];
  connections: Record<string, Connection>;
}

const listKey = "workspaces";
const intentKey = "workspace-lifecycle";

type WorkspaceIntentKind = "remember" | "forget";

interface WorkspaceIntent {
  kind: WorkspaceIntentKind;
  revision: number;
}

interface StoredToken {
  token: string;
  revision: number;
}

interface WorkspaceLifecycle {
  generation: number;
  queue: Promise<void>;
}

interface WorkspaceLifecycleOperation {
  server: string;
  lifecycle: WorkspaceLifecycle;
  generation: number;
  intent?: WorkspaceIntent;
}

const workspaceLifecycles = new Map<string, WorkspaceLifecycle>();
let workspaceListQueue = Promise.resolve();
let workspaceIntentQueue = Promise.resolve();

export const useWorkspacesStore = create<WorkspacesState>(() => ({
  loaded: false,
  workspaces: [],
  connections: {},
}));

function tokenKey(server: string): string {
  return `token-${server.replace(/[^A-Za-z0-9._-]/g, "_")}`;
}

function isWorkspace(value: unknown): value is Workspace {
  if (typeof value !== "object" || value === null) return false;
  if (!("server" in value) || !("name" in value)) return false;
  return typeof value.server === "string" && typeof value.name === "string";
}

function readList(text: string | null): Workspace[] {
  if (text === null) return [];
  try {
    const list: unknown = JSON.parse(text);
    return Array.isArray(list) ? list.filter(isWorkspace) : [];
  } catch {
    return [];
  }
}

function isWorkspaceIntent(value: unknown): value is WorkspaceIntent {
  if (typeof value !== "object" || value === null) return false;
  if (!("kind" in value) || !("revision" in value)) return false;
  return (
    (value.kind === "remember" || value.kind === "forget") &&
    typeof value.revision === "number" &&
    Number.isSafeInteger(value.revision) &&
    value.revision > 0
  );
}

function readWorkspaceIntents(text: string | null): Record<string, WorkspaceIntent> {
  if (text === null) return {};
  try {
    const intents: unknown = JSON.parse(text);
    if (typeof intents !== "object" || intents === null || Array.isArray(intents)) return {};
    return Object.fromEntries(
      Object.entries(intents).filter((entry): entry is [string, WorkspaceIntent] =>
        isWorkspaceIntent(entry[1]),
      ),
    );
  } catch {
    return {};
  }
}

function readStoredToken(text: string | null): StoredToken | null {
  if (text === null) return null;
  try {
    const value: unknown = JSON.parse(text);
    if (
      typeof value === "object" &&
      value !== null &&
      "token" in value &&
      "revision" in value &&
      typeof value.token === "string" &&
      typeof value.revision === "number" &&
      Number.isSafeInteger(value.revision) &&
      value.revision > 0
    ) {
      return { token: value.token, revision: value.revision };
    }
  } catch {}
  return { token: text, revision: 0 };
}

async function loadWorkspaceIntents(): Promise<Record<string, WorkspaceIntent>> {
  return readWorkspaceIntents(await readSecret(intentKey));
}

export async function loadWorkspaces(): Promise<void> {
  const intents = await loadWorkspaceIntents();
  const stored = readList(await readSecret(listKey));
  const listed = new Map(stored.map((workspace) => [workspace.server, workspace]));
  for (const [server, intent] of Object.entries(intents)) {
    if (intent.kind === "remember" && !listed.has(server)) {
      listed.set(server, { server, name: serverName(server) });
    }
  }

  const workspaces: Workspace[] = [];
  const connections: Record<string, Connection> = {};
  const removeTokens = new Set(
    Object.entries(intents)
      .filter(([, intent]) => intent.kind === "forget")
      .map(([server]) => server),
  );
  const storedTokens = await Promise.all(
    [...listed.values()].map(
      async (workspace) =>
        [workspace, readStoredToken(await readSecret(tokenKey(workspace.server)))] as const,
    ),
  );
  for (const [workspace, storedToken] of storedTokens) {
    const intent = intents[workspace.server];
    if (intent?.kind === "forget") {
      removeTokens.add(workspace.server);
      continue;
    }
    if (intent?.kind === "remember" && storedToken?.revision !== intent.revision) {
      removeTokens.add(workspace.server);
      continue;
    }
    if (storedToken === null) {
      if (intent?.kind === "remember") {
        removeTokens.add(workspace.server);
      } else {
        workspaces.push(workspace);
      }
      continue;
    }
    workspaces.push(workspace);
    connections[workspace.server] = { server: workspace.server, token: storedToken.token };
  }

  useWorkspacesStore.setState({ workspaces, connections, loaded: true });

  if (Object.keys(intents).length === 0) return;
  await writeSecret(listKey, JSON.stringify(workspaces));
  await Promise.all([...removeTokens].map((server) => deleteSecret(tokenKey(server))));
  await Promise.all([...removeTokens].map((server) => clearVaultActivity(server)));
  const clear = workspaceIntentQueue
    .catch(() => undefined)
    .then(async () => {
      const current = await loadWorkspaceIntents();
      const remaining = Object.fromEntries(
        Object.entries(current).filter(
          ([server, intent]) => intents[server]?.revision !== intent.revision,
        ),
      );
      if (Object.keys(remaining).length !== Object.keys(current).length) {
        await writeSecret(intentKey, JSON.stringify(remaining));
      }
    });
  workspaceIntentQueue = clear;
  await clear;
}

function workspaceLifecycle(server: string): WorkspaceLifecycleOperation {
  const lifecycle = workspaceLifecycles.get(server) ?? {
    generation: 0,
    queue: Promise.resolve(),
  };
  workspaceLifecycles.set(server, lifecycle);
  lifecycle.generation += 1;
  return { server, lifecycle, generation: lifecycle.generation };
}

function ownsWorkspaceLifecycle(operation: WorkspaceLifecycleOperation): boolean {
  return (
    workspaceLifecycles.get(operation.server) === operation.lifecycle &&
    operation.lifecycle.generation === operation.generation
  );
}

function stageWorkspaceIntent(
  operation: WorkspaceLifecycleOperation,
  kind: WorkspaceIntentKind,
): Promise<void> {
  const queued = workspaceIntentQueue
    .catch(() => undefined)
    .then(async () => {
      const intents = await loadWorkspaceIntents();
      if (!ownsWorkspaceLifecycle(operation)) return;
      const previousToken = readStoredToken(await readSecret(tokenKey(operation.server)));
      const intent = {
        kind,
        revision:
          Math.max(intents[operation.server]?.revision ?? 0, previousToken?.revision ?? 0) + 1,
      };
      await writeSecret(intentKey, JSON.stringify({ ...intents, [operation.server]: intent }));
      operation.intent = intent;
    });
  workspaceIntentQueue = queued;
  return queued;
}

function clearWorkspaceIntent(operation: WorkspaceLifecycleOperation): Promise<void> {
  const queued = workspaceIntentQueue
    .catch(() => undefined)
    .then(async () => {
      const intents = await loadWorkspaceIntents();
      if (
        !ownsWorkspaceLifecycle(operation) ||
        operation.intent === undefined ||
        intents[operation.server]?.revision !== operation.intent.revision
      ) {
        return;
      }
      const { [operation.server]: _, ...remaining } = intents;
      await writeSecret(intentKey, JSON.stringify(remaining));
    });
  workspaceIntentQueue = queued;
  return queued;
}

function runWorkspaceLifecycle(
  operation: WorkspaceLifecycleOperation,
  mutation: () => Promise<void>,
): Promise<void> {
  const queued = operation.lifecycle.queue
    .catch(() => undefined)
    .then(async () => {
      if (!ownsWorkspaceLifecycle(operation) || operation.intent === undefined) return;
      await mutation();
    });
  operation.lifecycle.queue = queued;
  return queued;
}

function writeWorkspaceList(
  operation: WorkspaceLifecycleOperation,
  connection: Connection | null,
): Promise<void> {
  const queued = workspaceListQueue
    .catch(() => undefined)
    .then(async () => {
      if (!ownsWorkspaceLifecycle(operation)) return;
      const state = useWorkspacesStore.getState();
      const others = state.workspaces.filter((workspace) => workspace.server !== operation.server);
      const workspaces =
        connection === null
          ? others
          : [...others, { server: operation.server, name: serverName(operation.server) }];
      await writeSecret(listKey, JSON.stringify(workspaces));
      if (!ownsWorkspaceLifecycle(operation)) return;
      const connections =
        connection === null
          ? Object.fromEntries(
              Object.entries(state.connections).filter(([server]) => server !== operation.server),
            )
          : { ...state.connections, [operation.server]: connection };
      useWorkspacesStore.setState({ workspaces, connections });
    });
  workspaceListQueue = queued;
  return queued;
}

async function rememberWorkspaceOperation(
  operation: WorkspaceLifecycleOperation,
  token: string,
): Promise<void> {
  await clearVaultActivity(operation.server);
  if (!ownsWorkspaceLifecycle(operation) || operation.intent === undefined) return;
  await writeSecret(
    tokenKey(operation.server),
    JSON.stringify({ token, revision: operation.intent.revision }),
  );
  if (!ownsWorkspaceLifecycle(operation)) return;
  await writeWorkspaceList(operation, { server: operation.server, token });
  await clearWorkspaceIntent(operation);
}

async function forgetWorkspaceOperation(operation: WorkspaceLifecycleOperation): Promise<void> {
  await clearVaultActivity(operation.server);
  if (!ownsWorkspaceLifecycle(operation)) return;
  await deleteSecret(tokenKey(operation.server));
  if (!ownsWorkspaceLifecycle(operation)) return;
  await writeWorkspaceList(operation, null);
  await clearWorkspaceIntent(operation);
}

export async function rememberWorkspace(server: string, token: string): Promise<void> {
  const operation = workspaceLifecycle(server);
  await stageWorkspaceIntent(operation, "remember");
  await runWorkspaceLifecycle(operation, async () => rememberWorkspaceOperation(operation, token));
}

export function startForgetWorkspace(server: string): () => Promise<void> {
  const operation = workspaceLifecycle(server);
  return async () => {
    await stageWorkspaceIntent(operation, "forget");
    await runWorkspaceLifecycle(operation, async () => forgetWorkspaceOperation(operation));
  };
}

export async function forgetWorkspace(server: string): Promise<void> {
  await startForgetWorkspace(server)();
}
