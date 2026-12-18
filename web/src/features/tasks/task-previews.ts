import type { Task } from "~/api/types";
import { TaskReview } from "~/api/types";
import { pageDirectives, type PageDirective } from "~/features/pages/page-directives";

export interface TaskPreview {
  readonly sessionId: string;
  readonly page: PageDirective;
}

export function taskPreview(task: Task): TaskPreview | null {
  if (task.state !== TaskReview || task.thread === undefined) return null;
  const page = pageDirectives(task.thread.summary)[0];
  if (page === undefined) return null;
  return { sessionId: task.thread.sessionId, page };
}
