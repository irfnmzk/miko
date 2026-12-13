import { PlusIcon, SquarePenIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { Empty } from "~/components/ui/empty";
import { EmptyContent } from "~/components/ui/empty-content";
import { EmptyDescription } from "~/components/ui/empty-description";
import { EmptyHeader } from "~/components/ui/empty-header";
import { EmptyTitle } from "~/components/ui/empty-title";
import { SidebarInset } from "~/components/ui/sidebar-inset";
import { useOpenDraft } from "~/features/drafts/use-open-draft";
import { cn } from "~/lib/utils";
import { collapsedSidebarTitlebarInsetClassName } from "~/lib/workspace-titlebar";
import { openCreateBotDialog } from "~/state/bot-dialogs-store";
import { showSidebarView } from "~/state/sidebar-view-store";

export function NoActiveSessionState() {
  const openDraft = useOpenDraft();

  return (
    <SidebarInset className="h-dvh min-h-0 overflow-hidden overscroll-y-none">
      <div className="flex min-h-0 min-w-0 flex-1 flex-col overflow-x-hidden bg-background">
        <header
          className={cn(
            "flex h-[var(--workspace-topbar-height)]! min-h-[var(--workspace-topbar-height)]! max-h-[var(--workspace-topbar-height)]! shrink-0 items-center gap-3 border-b border-border pl-(--workspace-gutter-start) pr-(--workspace-gutter-end)",
            collapsedSidebarTitlebarInsetClassName,
          )}
        >
          <div className="flex items-center gap-2">
            <span className="text-sm font-medium text-foreground md:text-muted-foreground/60">
              Nothing open
            </span>
          </div>
        </header>
        <Empty className="flex-1">
          <div className="w-full max-w-lg px-8 py-12">
            <EmptyHeader className="max-w-none">
              <EmptyTitle>Pick a bot to continue</EmptyTitle>
              <EmptyDescription>
                Open a bot from the sidebar, make a new one, or start a coding session.
              </EmptyDescription>
            </EmptyHeader>
            <EmptyContent className="mx-auto mt-6 flex-row justify-center">
              <Button onClick={openCreateBotDialog}>
                <PlusIcon />
                New bot
              </Button>
              <Button
                variant="outline"
                onClick={() => {
                  showSidebarView("sessions");
                  openDraft();
                }}
              >
                <SquarePenIcon />
                New session
              </Button>
            </EmptyContent>
          </div>
        </Empty>
      </div>
    </SidebarInset>
  );
}
