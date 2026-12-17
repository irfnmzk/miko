import type { ReactNode } from "react";

import type { Item, Session } from "~/api/types";
import { LoadingState } from "~/components/ui/loading-state";
import { ChatComposer } from "~/features/chat/chat-composer";
import { MessagesTimeline } from "~/features/chat/messages-timeline";

export interface ComposerOverlay {
  height: number;
  measureRef: (element: HTMLElement | null) => () => void;
}

export function ChatCanvas({
  sessionId,
  session,
  items,
  itemsLoaded,
  error,
  composerOverlay,
  showActivity = true,
  composer,
  leading,
}: {
  sessionId: string;
  session: Session | null;
  items: Item[];
  itemsLoaded: boolean;
  error: string | null;
  composerOverlay: ComposerOverlay;
  showActivity?: boolean;
  composer?: ReactNode;
  leading?: ReactNode;
}) {
  return (
    <div className="relative flex min-h-0 min-w-0 flex-1" data-chat-canvas>
      <div className="relative flex min-h-0 min-w-0 flex-1 flex-col bg-background">
        {itemsLoaded ? (
          <MessagesTimeline
            key={sessionId}
            sessionId={sessionId}
            items={items}
            running={session?.running ?? false}
            error={error}
            bottomInset={composerOverlay.height}
            showActivity={showActivity}
            leading={leading}
          />
        ) : (
          <LoadingState label="Loading messages" />
        )}
      </div>
      <div
        ref={composerOverlay.measureRef}
        className="pointer-events-none absolute inset-x-0 bottom-0 z-20 pt-1.5 sm:pt-2"
        data-chat-composer-overlay="true"
      >
        <div className="chat-composer-lane w-full">
          <div
            className="group/composer-stack pointer-events-auto relative z-10 mx-auto w-full max-w-(--chat-content-max-width)"
            data-chat-composer-stack="true"
          >
            <div className="relative z-10">
              {composer ?? (
                <ChatComposer
                  key={sessionId}
                  sessionId={sessionId}
                  session={session}
                  items={items}
                />
              )}
              <div
                aria-hidden
                className="h-[calc(env(safe-area-inset-bottom)+1rem)] sm:h-[calc(env(safe-area-inset-bottom)+1.25rem)]"
              />
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
