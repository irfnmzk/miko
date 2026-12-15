import { SidebarInset } from "~/components/ui/sidebar-inset";
import { BotTitlebarControls } from "~/features/bots/bot-titlebar-controls";
import { ComposerForm } from "~/features/chat/composer-form";
import { ToBar } from "~/features/groups/to-bar";
import { newGroupPlaceholder, useNewGroup } from "~/features/groups/use-new-group";
import { cn } from "~/lib/utils";
import { collapsedSidebarTitlebarInsetClassName } from "~/lib/workspace-titlebar";

function hint(memberCount: number): string {
  if (memberCount === 0) return "Pick 2 or more bots, then write the first message.";
  if (memberCount === 1) return "Pick one more bot.";
  return "Write the first message to start the group.";
}

export function NewGroupView() {
  const draft = useNewGroup();

  return (
    <SidebarInset className="h-[var(--visual-viewport-height,100svh)] min-h-0 overflow-hidden overscroll-y-none md:h-dvh">
      <div className="relative flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden bg-background">
        <BotTitlebarControls />
        <header
          className={cn(
            "flex h-[var(--workspace-topbar-height)] min-h-[var(--workspace-topbar-height)] shrink-0 items-center justify-center pt-3 text-sm font-medium text-foreground",
            collapsedSidebarTitlebarInsetClassName,
          )}
        >
          New group
        </header>
        <ToBar bots={draft.available} members={draft.members} onChange={draft.changeMembers} />
        <div className="flex min-h-0 flex-1 flex-col items-center justify-center gap-2 px-6 text-center">
          <p className="text-sm text-muted-foreground">{hint(draft.members.length)}</p>
          {draft.error ? (
            <p role="alert" className="text-xs text-destructive-foreground">
              {draft.error}
            </p>
          ) : null}
        </div>
        <div className="mx-auto w-full max-w-3xl px-3 pb-3">
          <ComposerForm input={draft.input} sessionId={null} placeholder={newGroupPlaceholder} />
        </div>
      </div>
    </SidebarInset>
  );
}
