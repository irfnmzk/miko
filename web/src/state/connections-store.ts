import { create } from "zustand";

import type { Connection } from "~/api/types";

interface ConnectionsState {
  connections: Connection[];
}

export const useConnectionsStore = create<ConnectionsState>(() => ({
  connections: [],
}));

export function replaceConnections(connections: Connection[]) {
  useConnectionsStore.setState({ connections });
}

export function needsAttention(connection: Connection): boolean {
  return connection.status !== "connected" || connection.changedTools > 0;
}

export function attentionCount(connections: Connection[]): number {
  return connections.filter(needsAttention).length;
}
