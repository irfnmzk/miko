import type { Task } from "~/api/types";
import {
  TaskBlocked,
  TaskDone,
  TaskDropped,
  TaskNeedsYou,
  TaskReview,
  TaskTodo,
  TaskWorking,
} from "~/api/types";

const labels: Record<string, string> = {
  [TaskNeedsYou]: "Needs you",
  [TaskReview]: "Ready",
  [TaskWorking]: "Working",
  [TaskTodo]: "To do",
  [TaskBlocked]: "Blocked",
  [TaskDone]: "Done",
  [TaskDropped]: "Dropped",
};

const openOrder = [TaskNeedsYou, TaskReview, TaskWorking, TaskTodo, TaskBlocked];

export function taskStateLabel(task: Task): string {
  return labels[task.state] ?? "To do";
}

export function isSettledTask(task: Task): boolean {
  return task.state === TaskDone || task.state === TaskDropped;
}

function openRank(task: Task): number {
  const rank = openOrder.indexOf(task.state);
  return rank < 0 ? openOrder.length : rank;
}

export function openTasks(tasks: readonly Task[]): Task[] {
  return tasks.filter((task) => !isSettledTask(task)).toSorted((a, b) => openRank(a) - openRank(b));
}

export function settledTasks(tasks: readonly Task[]): Task[] {
  return tasks.filter(isSettledTask);
}

export function sidebarThreadTasks(tasks: readonly Task[], activeThreadId: string | null): Task[] {
  return tasks.filter((task) => {
    if (task.thread === undefined || task.state === TaskTodo) return false;
    if (task.thread.id === activeThreadId) return true;
    return task.state !== TaskDone && task.state !== TaskDropped;
  });
}

export function isWaitingOnYou(task: Task, running: boolean): boolean {
  return (task.state === TaskNeedsYou || task.state === TaskReview) && !running;
}

export function waitingLabel(task: Task): string {
  return task.state === TaskReview ? "Ready to review" : "Waiting on you";
}

export function opensThreadOnClick(task: Task): boolean {
  return task.thread === undefined && task.state === TaskTodo;
}
