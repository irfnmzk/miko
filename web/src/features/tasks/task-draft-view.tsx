import type { Bot } from "~/api/types";
import { SidebarInset } from "~/components/ui/sidebar-inset";
import { TaskDraft } from "~/features/tasks/task-draft";
import { useCloseThreadPane } from "~/features/threads/use-close-thread-pane";

export function TaskDraftView({ bot, draft }: { bot: Bot; draft: string }) {
  const close = useCloseThreadPane(bot.id);

  return (
    <SidebarInset className="h-[var(--visual-viewport-height,100svh)] min-h-0 overflow-hidden overscroll-y-none md:h-dvh">
      <div className="relative flex min-h-0 min-w-0 flex-1 overflow-hidden bg-background">
        <TaskDraft bot={bot} draft={draft} onClose={close} />
      </div>
    </SidebarInset>
  );
}
