import type { ClaudeLimit } from "~/api/types";

const limitNames: Record<string, string> = {
  five_hour: "5-hour limit",
  seven_day: "Weekly limit",
  seven_day_opus: "Weekly Opus limit",
  seven_day_sonnet: "Weekly Sonnet limit",
};

export function limitName(kind: string): string {
  return limitNames[kind] ?? kind.replaceAll("_", " ");
}

function resetTime(resetsAt: string): string {
  const moment = new Date(resetsAt);
  if (Number.isNaN(moment.getTime()) || moment.getTime() <= 0) return "";
  return moment.toLocaleString(undefined, {
    weekday: "short",
    hour: "numeric",
    minute: "2-digit",
  });
}

export function limitLine(limit: ClaudeLimit): string {
  const used = limit.reached ? "Limit reached" : `${Math.round(limit.percent)}% used`;
  const reset = resetTime(limit.resetsAt);
  return reset === "" ? used : `${used} · resets ${reset}`;
}

export function accountLine(account: string): string {
  return account === "" ? "Signed in" : `Signed in as ${account}`;
}
