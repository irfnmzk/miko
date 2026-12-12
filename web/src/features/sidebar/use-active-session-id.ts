import { useParams } from "@tanstack/react-router";

export function useActiveSessionId(): string | null {
  const params = useParams({ strict: false });
  return params.sessionId ?? null;
}
