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

interface WorkspaceLifecycle {
  generation: number;
  queue: Promise<void>;
}

interface WorkspaceLifecycleOperation {
  server: string;
  lifecycle: WorkspaceLifecycle;
  generation: number;
}

const workspaceLifecycles = new Map<string, WorkspaceLifecycle>();
let workspaceListQueue = Promise.resolve();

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

async function connectionOf(workspace: Workspace): Promise<Connection | null> {
  const token = await readSecret(tokenKey(workspace.server));
  return token === null ? null : { server: workspace.server, token };
}

export async function loadWorkspaces(): Promise<void> {
  const workspaces = readList(await readSecret(listKey));
  const found = await Promise.all(workspaces.map(connectionOf));
  const connections = Object.fromEntries(
    found.filter((item) => item !== null).map((item) => [item.server, item]),
  );
  useWorkspacesStore.setState({ workspaces, connections, loaded: true });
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

function runWorkspaceLifecycle(
  operation: WorkspaceLifecycleOperation,
  mutation: () => Promise<void>,
): Promise<void> {
  const queued = operation.lifecycle.queue
    .catch(() => undefined)
    .then(async () => {
      if (!ownsWorkspaceLifecycle(operation)) return;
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
  if (!ownsWorkspaceLifecycle(operation)) return;
  await writeSecret(tokenKey(operation.server), token);
  if (!ownsWorkspaceLifecycle(operation)) return;
  await writeWorkspaceList(operation, { server: operation.server, token });
}

async function forgetWorkspaceOperation(operation: WorkspaceLifecycleOperation): Promise<void> {
  await clearVaultActivity(operation.server);
  if (!ownsWorkspaceLifecycle(operation)) return;
  await deleteSecret(tokenKey(operation.server));
  if (!ownsWorkspaceLifecycle(operation)) return;
  await writeWorkspaceList(operation, null);
}

export async function rememberWorkspace(server: string, token: string): Promise<void> {
  const operation = workspaceLifecycle(server);
  await runWorkspaceLifecycle(operation, async () => rememberWorkspaceOperation(operation, token));
}

export function startForgetWorkspace(server: string): () => Promise<void> {
  const operation = workspaceLifecycle(server);
  return () => runWorkspaceLifecycle(operation, async () => forgetWorkspaceOperation(operation));
}

export async function forgetWorkspace(server: string): Promise<void> {
  await startForgetWorkspace(server)();
}
