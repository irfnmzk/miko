import { MessageSquareIcon } from "lucide-react";

import { Empty } from "~/components/ui/empty";
import { EmptyDescription } from "~/components/ui/empty-description";
import { EmptyHeader } from "~/components/ui/empty-header";
import { EmptyMedia } from "~/components/ui/empty-media";
import { EmptyTitle } from "~/components/ui/empty-title";
import { Spinner } from "~/components/ui/spinner";

export function EmptyTimeline({ bottomInset, running }: { bottomInset: number; running: boolean }) {
  return (
    <div
      className="relative flex min-h-0 flex-1 items-center justify-center ps-(--chat-lane-inset-start) pe-(--chat-lane-inset-end)"
      style={{ paddingBottom: bottomInset }}
    >
      {running ? (
        <div role="status" className="flex items-center gap-2 text-sm text-muted-foreground">
          <Spinner size="sm" tone="muted" />
          Waiting for a reply…
        </div>
      ) : (
        <Empty size="compact">
          <EmptyMedia variant="icon">
            <MessageSquareIcon />
          </EmptyMedia>
          <EmptyHeader>
            <EmptyTitle>No messages yet</EmptyTitle>
            <EmptyDescription>Send a message to start the conversation.</EmptyDescription>
          </EmptyHeader>
        </Empty>
      )}
    </div>
  );
}
