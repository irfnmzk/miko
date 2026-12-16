import { CheckIcon } from "lucide-react";

import type { Thread } from "~/api/types";
import { Spinner } from "~/components/ui/spinner";
import { threadStatusLabel, threadTone } from "~/features/threads/thread-status";
import { cn } from "~/lib/utils";

const dotClassNames = {
  waiting: "bg-warning ring-2 ring-warning/25",
  ready: "bg-success ring-2 ring-success/25",
};

export function ThreadStatusDot({ thread }: { thread: Thread }) {
  const tone = threadTone(thread);
  const label = threadStatusLabel(thread);
  return (
    <span role="img" aria-label={label} title={label} className="flex size-4 shrink-0 items-center">
      {tone === "working" ? <Spinner size="xs" className="mx-auto text-icon-muted" /> : null}
      {tone === "done" ? <CheckIcon className="mx-auto size-3.5 text-muted-foreground" /> : null}
      {tone === "waiting" || tone === "ready" ? (
        <span className={cn("mx-auto size-2 rounded-full", dotClassNames[tone])} />
      ) : null}
    </span>
  );
}
