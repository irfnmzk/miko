import { useParams } from "@tanstack/react-router";

export function useRouteGroup(): string | null {
  const params: { groupId?: string } = useParams({ strict: false });
  return params.groupId ?? null;
}
