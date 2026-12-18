import { ArrowLeftIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { LoadingState } from "~/components/ui/loading-state";

export function ThreadPaneMissing({ loading, onClose }: { loading: boolean; onClose: () => void }) {
  return (
    <div className="flex min-h-0 min-w-0 flex-1 flex-col" data-chat-column>
      <header
        data-chat-header
        className="flex h-[var(--workspace-topbar-height)] min-h-[var(--workspace-topbar-height)] shrink-0 items-center bg-background pt-[var(--workspace-controls-top)] pl-2"
      >
        <Button
          size="icon-sm"
          variant="ghost"
          aria-label="Close task"
          title="Close task"
          className="[-webkit-app-region:no-drag]"
          onClick={onClose}
        >
          <ArrowLeftIcon />
        </Button>
      </header>
      {loading ? (
        <LoadingState label="Loading task" />
      ) : (
        <p className="flex flex-1 items-center justify-center text-sm text-muted-foreground">
          This thread is gone.
        </p>
      )}
    </div>
  );
}
