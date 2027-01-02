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

export async function rememberWorkspace(server: string, token: string): Promise<void> {
  await clearVaultActivity(server);
  await writeSecret(tokenKey(server), token);
  const state = useWorkspacesStore.getState();
  const others = state.workspaces.filter((item) => item.server !== server);
  const workspaces = [...others, { server, name: serverName(server) }];
  await writeSecret(listKey, JSON.stringify(workspaces));
  useWorkspacesStore.setState({
    workspaces,
    connections: { ...state.connections, [server]: { server, token } },
  });
}

export async function forgetWorkspace(server: string): Promise<void> {
  await clearVaultActivity(server);
  await deleteSecret(tokenKey(server));
  const state = useWorkspacesStore.getState();
  const workspaces = state.workspaces.filter((item) => item.server !== server);
  await writeSecret(listKey, JSON.stringify(workspaces));
  const connections = Object.fromEntries(
    Object.entries(state.connections).filter(([known]) => known !== server),
  );
  useWorkspacesStore.setState({ workspaces, connections });
}
