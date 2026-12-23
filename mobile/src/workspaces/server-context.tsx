import { createContext, use, type ReactNode } from "react";

import type { Connection } from "@/api/connection";
import { useWorkspacesStore } from "@/workspaces/workspaces-store";

const ServerContext = createContext<string | null>(null);

export function ServerProvider(props: { server: string; children: ReactNode }) {
  return <ServerContext value={props.server}>{props.children}</ServerContext>;
}

export function useServer(): string {
  const server = use(ServerContext);
  if (server === null) throw new Error("No workspace is chosen for this screen.");
  return server;
}

export function useConnection(): Connection {
  const server = useServer();
  const connection = useWorkspacesStore((state) => state.connections[server]);
  if (connection === undefined) throw new Error("This workspace isn't paired any more.");
  return connection;
}
