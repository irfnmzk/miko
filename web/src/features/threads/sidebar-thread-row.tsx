import { Link } from "@tanstack/react-router";

import type { Thread } from "~/api/types";
import { sidebarRowSurfaceClassName } from "~/features/sidebar/sidebar-row-classes";
import { ThreadStatusDot } from "~/features/threads/thread-status-dot";

export function SidebarThreadRow({ thread, isActive }: { thread: Thread; isActive: boolean }) {
  return (
    <li className="list-none">
      <Link
        to="/bots/$botId/threads/$threadId"
        params={{ botId: thread.botId, threadId: thread.id }}
        aria-current={isActive ? "page" : undefined}
        className={sidebarRowSurfaceClassName(isActive, false)}
      >
        <span className="flex h-8 min-w-0 items-center gap-2 px-(--sidebar-row-content-inset)">
          <ThreadStatusDot thread={thread} />
          <span className="min-w-0 truncate text-sm text-sidebar-foreground" dir="auto">
            {thread.title}
          </span>
        </span>
      </Link>
    </li>
  );
}
