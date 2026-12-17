import type { Session } from "~/api/types";

export function composerBlocked(session: Session | null, frozen: boolean): boolean {
  if (frozen) return true;
  if (session === null || !session.running) return false;
  return !session.canSteer;
}
