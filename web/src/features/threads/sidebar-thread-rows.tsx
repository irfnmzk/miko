import { SidebarThreadRow } from "~/features/threads/sidebar-thread-row";
import { useSidebarThreads } from "~/features/threads/use-sidebar-threads";

export function SidebarThreadRows({ botId }: { botId: string }) {
  const sidebar = useSidebarThreads(botId);
  if (sidebar.threads.length === 0) return null;

  return (
    <li className="list-none">
      <ul
        aria-label="Threads"
        className="ms-5 flex flex-col gap-0.5 border-s border-sidebar-border ps-1.5"
      >
        {sidebar.threads.map((thread) => (
          <SidebarThreadRow
            key={thread.id}
            thread={thread}
            isActive={thread.id === sidebar.activeThreadId}
          />
        ))}
      </ul>
    </li>
  );
}
