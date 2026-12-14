import type { PlanEntry } from "~/api/types";

export function planProgress(plan: PlanEntry[]) {
  const done = plan.filter((step) => step.status === "completed").length;
  return { done, total: plan.length, finished: plan.length > 0 && done === plan.length };
}

export function planStatusLabel(status: string): string {
  if (status === "completed") return "Completed";
  if (status === "in_progress") return "Running";
  return "Pending";
}

export interface PlanStep {
  key: string;
  content: string;
  status: string;
}

export function planSteps(plan: PlanEntry[]): PlanStep[] {
  return plan.map((entry, position) => ({
    key: `${position}:${entry.content}`,
    content: entry.content,
    status: entry.status,
  }));
}

export function currentStepLabel(plan: PlanEntry[]): string {
  const progress = planProgress(plan);
  if (progress.total === 0) return "";
  const step = Math.min(progress.done + 1, progress.total);
  return `Step ${step} of ${progress.total}`;
}
