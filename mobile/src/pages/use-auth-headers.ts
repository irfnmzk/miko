import { useConnection } from "@/workspaces/server-context";

export function useAuthHeaders(): Record<string, string> {
  const connection = useConnection();
  return { Authorization: `Bearer ${connection.token}` };
}
