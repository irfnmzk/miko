import { Empty } from "~/components/ui/empty";
import { SidebarInset } from "~/components/ui/sidebar-inset";
import { useModelReady } from "~/features/harnesses/use-model-ready";
import { ConnectModelPrompt } from "~/features/sidebar/connect-model-prompt";
import { PickBotPrompt } from "~/features/sidebar/pick-bot-prompt";
import { cn } from "~/lib/utils";
import { collapsedSidebarTitlebarInsetClassName } from "~/lib/workspace-titlebar";

export function NoActiveSessionState() {
  const model = useModelReady();
  const needsModel = model.known && !model.ready;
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
            {needsModel ? <ConnectModelPrompt /> : <PickBotPrompt />}
          </div>
        </Empty>
      </div>
    </SidebarInset>
  );
}
