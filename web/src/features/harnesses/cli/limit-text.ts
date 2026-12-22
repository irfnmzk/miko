import type { CLILimit } from "~/api/types";

const limitNames: Record<string, string> = {
  five_hour: "5-hour limit",
  seven_day: "Weekly limit",
  seven_day_opus: "Weekly Opus limit",
  seven_day_sonnet: "Weekly Sonnet limit",
  thirty_day: "Monthly limit",
};

export function limitName(limit: Pick<CLILimit, "kind" | "name">): string {
  const window = limitNames[limit.kind] ?? limit.kind.replaceAll("_", " ");
  if (limit.name === "") return window;
  return `${limit.name} · ${window.charAt(0).toLowerCase()}${window.slice(1)}`;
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

export function limitLine(limit: CLILimit): string {
  const used = limit.reached ? "Limit reached" : `${Math.round(limit.percent)}% used`;
  const reset = resetTime(limit.resetsAt);
  return reset === "" ? used : `${used} · resets ${reset}`;
}

export function accountLine(account: string, plan: string): string {
  const signedIn = account === "" ? "Signed in" : `Signed in as ${account}`;
  return plan === "" ? signedIn : `${signedIn} · ${planName(plan)}`;
}

function planName(plan: string): string {
  return plan.charAt(0).toUpperCase() + plan.slice(1);
}
