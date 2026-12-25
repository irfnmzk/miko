export type OlderPageLoadStatus = "idle" | "loading" | "complete" | "failed";

export interface OlderPageLoadAttempt {
  scope: string;
  boundary: string;
  status: Exclude<OlderPageLoadStatus, "idle">;
}

export function olderPageBoundary(scope: string, firstItemId: string | undefined): string {
  return JSON.stringify([scope, firstItemId]);
}

export function olderPageLoadStatus(
  attempt: OlderPageLoadAttempt | null,
  boundary: string,
): OlderPageLoadStatus {
  return attempt?.boundary === boundary ? attempt.status : "idle";
}

export function canStartOlderPageLoad(
  attempt: OlderPageLoadAttempt | null,
  boundary: string,
  retry: boolean,
): boolean {
  const status = olderPageLoadStatus(attempt, boundary);
  return status === "idle" || (retry && (status === "failed" || status === "complete"));
}

export function historyIsLoading(
  needsOlder: boolean,
  hasOlder: boolean,
  status: OlderPageLoadStatus,
): boolean {
  return needsOlder && hasOlder && status !== "failed" && status !== "complete";
}
