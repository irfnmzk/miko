import { SquarePenIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { Empty } from "~/components/ui/empty";
import { EmptyContent } from "~/components/ui/empty-content";
import { EmptyDescription } from "~/components/ui/empty-description";
import { EmptyHeader } from "~/components/ui/empty-header";
import { EmptyTitle } from "~/components/ui/empty-title";
import { SidebarInset } from "~/components/ui/sidebar-inset";
import { Spinner } from "~/components/ui/spinner";
import { useCreateSession } from "~/features/sidebar/use-create-session";
import { cn } from "~/lib/utils";
import { collapsedSidebarTitlebarInsetClassName } from "~/lib/workspace-titlebar";

export function NoActiveSessionState() {
  const { createNewSession, creating } = useCreateSession();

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
              No active session
            </span>
          </div>
        </header>
        <Empty className="flex-1">
          <div className="w-full max-w-lg px-8 py-12">
            <EmptyHeader className="max-w-none">
              <EmptyTitle>Pick a session to continue</EmptyTitle>
              <EmptyDescription>
                Select an existing session or create a new one to get started.
              </EmptyDescription>
            </EmptyHeader>
            <EmptyContent className="mx-auto mt-6">
              <Button disabled={creating} onClick={() => void createNewSession()}>
                {creating ? <Spinner /> : <SquarePenIcon />}
                New session
              </Button>
            </EmptyContent>
          </div>
        </Empty>
      </div>
    </SidebarInset>
  );
}
