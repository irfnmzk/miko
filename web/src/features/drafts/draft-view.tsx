import { SidebarInset } from "~/components/ui/sidebar-inset";
import { ChatHeader } from "~/features/chat/chat-header";
import { TurnErrorRow } from "~/features/chat/turn-error-row";
import { DraftComposer } from "~/features/drafts/draft-composer";
import { DraftHeadline } from "~/features/drafts/draft-headline";
import { useDraft } from "~/features/drafts/use-draft";
import { cn } from "~/lib/utils";
import { collapsedSidebarTitlebarInsetClassName } from "~/lib/workspace-titlebar";

export function DraftView({ draftId }: { draftId: string }) {
  const { draft, workspace } = useDraft(draftId);

  return (
    <SidebarInset className="h-svh min-h-0 overflow-hidden overscroll-y-none md:h-dvh">
      <div className="relative flex min-h-0 min-w-0 flex-1 overflow-hidden bg-background">
        <div className="flex min-h-0 min-w-0 flex-1 flex-col overflow-x-hidden" data-chat-column>
          <header
            data-chat-header
            className={cn(
              "relative flex h-[var(--workspace-topbar-height)] min-h-[var(--workspace-topbar-height)] shrink-0 items-center bg-background pl-(--workspace-gutter-start) pr-(--workspace-gutter-end)",
              collapsedSidebarTitlebarInsetClassName,
            )}
          >
            <ChatHeader project={workspace.project} title="New session" />
          </header>
          <div className="relative flex min-h-0 min-w-0 flex-1" data-chat-canvas>
            <div
              className="pointer-events-none absolute inset-0 z-20 flex flex-col before:basis-[max(0px,calc(50%-5rem))] *:shrink-0 [@media(max-height:34rem)]:before:basis-[max(0px,calc(100%-12rem))]"
              data-chat-composer-overlay="true"
            >
              <div className="chat-composer-lane w-full">
                <div
                  className="group/composer-stack pointer-events-auto relative z-10 mx-auto w-full max-w-(--chat-content-max-width)"
                  data-chat-composer-stack="true"
                >
                  <div className="absolute inset-x-0 bottom-full">
                    <div className="pb-4">
                      <DraftHeadline draftId={draft.id} project={workspace.project} />
                    </div>
                  </div>
                  <div className="relative z-10">
                    <DraftComposer key={draft.id} draft={draft} workspace={workspace} />
                    {draft.error ? (
                      <div className="absolute inset-x-0 top-full flex flex-col gap-1 pt-4">
                        <TurnErrorRow error={draft.error} />
                      </div>
                    ) : null}
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </SidebarInset>
  );
}
