import type { DiffScope, Session } from "~/api/types";
import { DiffBranch, DiffUncommitted } from "~/api/types";

export function defaultDiffScope(session: Pick<Session, "branch"> | null): DiffScope {
  if (session !== null && session.branch !== "") return DiffBranch;
  return DiffUncommitted;
}

export function diffScopeLabel(scope: DiffScope): string {
  return scope === DiffBranch ? "Changes" : "Uncommitted";
}

export function diffScopeLoadingLabel(scope: DiffScope): string {
  return scope === DiffBranch ? "Loading changes..." : "Loading uncommitted changes...";
}
