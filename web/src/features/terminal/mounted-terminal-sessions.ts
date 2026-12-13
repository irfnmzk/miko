export const maximumHiddenTerminalSessions = 10;

export function reconcileMountedTerminalSessions({
  current,
  knownSessionIds,
  activeSessionId,
  activeOpen,
  maximumHidden = maximumHiddenTerminalSessions,
}: {
  current: readonly string[];
  knownSessionIds: readonly string[];
  activeSessionId: string;
  activeOpen: boolean;
  maximumHidden?: number;
}): string[] {
  const known = new Set(knownSessionIds);
  const hidden = current.filter(
    (sessionId) => sessionId !== activeSessionId && known.has(sessionId),
  );
  const next = hidden.length > maximumHidden ? hidden.slice(-maximumHidden) : hidden;
  const activeMounted = current.includes(activeSessionId) && known.has(activeSessionId);
  if (activeOpen || activeMounted) next.push(activeSessionId);
  return next;
}

export function sameSessionIds(left: readonly string[], right: readonly string[]): boolean {
  return (
    left.length === right.length && left.every((sessionId, index) => sessionId === right[index])
  );
}
