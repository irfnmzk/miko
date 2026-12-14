import type { Bot, Group } from "~/api/types";
import { GroupNameMenu } from "~/features/groups/group-name-menu";
import { cn } from "~/lib/utils";
import { collapsedSidebarTitlebarInsetClassName } from "~/lib/workspace-titlebar";

export function GroupChatHeader({ group, members }: { group: Group; members: Bot[] }) {
  return (
    <header
      data-chat-header
      className={cn(
        "relative flex h-[var(--workspace-topbar-height)] min-h-[var(--workspace-topbar-height)] shrink-0 items-center bg-background pl-(--workspace-gutter-start) pr-(--workspace-gutter-end)",
        collapsedSidebarTitlebarInsetClassName,
      )}
    >
      <div className="pointer-events-none absolute inset-x-0 inset-y-0 flex items-center justify-center pt-3 px-[calc(7rem+var(--window-controls-width))]">
        <GroupNameMenu group={group} members={members} />
      </div>
    </header>
  );
}
