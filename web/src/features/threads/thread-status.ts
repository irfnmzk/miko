import type { Thread } from "~/api/types";
import { ThreadCleaned, ThreadFinished, ThreadOpen, ThreadReady } from "~/api/types";

export type ThreadTone = "working" | "waiting" | "ready" | "done";

const labels: Record<ThreadTone, string> = {
  working: "Working",
  waiting: "Waiting for you",
  ready: "Ready for you",
  done: "Finished",
};

export function isActiveThread(thread: Thread): boolean {
  return thread.state === ThreadOpen || thread.state === ThreadReady;
}

export function threadTone(thread: Thread): ThreadTone {
  if (thread.state === ThreadFinished || thread.state === ThreadCleaned) return "done";
  if (thread.running) return "working";
  if (thread.state === ThreadReady) return "ready";
  return "waiting";
}

export function threadStatusLabel(thread: Thread): string {
  return labels[threadTone(thread)];
}

export function activeThreads(threads: Thread[]): Thread[] {
  return threads.filter(isActiveThread);
}

export function finishedThreadCount(threads: Thread[]): number {
  return threads.length - activeThreads(threads).length;
}
