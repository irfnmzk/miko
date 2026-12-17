import { XIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { LoadingState } from "~/components/ui/loading-state";

export function ThreadPaneMissing({ loading, onClose }: { loading: boolean; onClose: () => void }) {
  return (
    <div className="flex min-h-0 min-w-0 flex-1 flex-col" data-chat-column>
      <header
        data-chat-header
        className="flex h-[var(--workspace-topbar-height)] min-h-[var(--workspace-topbar-height)] shrink-0 items-center justify-end bg-background pt-[var(--workspace-controls-top)] pr-3"
      >
        <Button
          size="icon-sm"
          variant="ghost"
          aria-label="Close thread"
          title="Close thread"
          className="[-webkit-app-region:no-drag]"
          onClick={onClose}
        >
          <XIcon />
        </Button>
      </header>
      {loading ? (
        <LoadingState label="Loading thread" />
      ) : (
        <p className="flex flex-1 items-center justify-center text-sm text-muted-foreground">
          This thread is gone.
        </p>
      )}
    </div>
  );
}
