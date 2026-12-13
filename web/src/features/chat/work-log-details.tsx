import type { ReactNode } from "react";

import { useFollowLiveScroll } from "~/features/chat/use-follow-live-scroll";
import { cn } from "~/lib/utils";

export type WorkLogDetailsKind = "text" | "panel" | "compact-panel";

const detailsClassNames: Record<WorkLogDetailsKind, string> = {
  text: "ms-7 flex max-h-96 flex-col gap-3 overflow-auto px-0.5 py-1 select-text",
  panel: "ms-7.5 mt-0.5 mb-1.5 pb-2",
  "compact-panel": "ms-7.5 my-0.5",
};

function stopPropagation(event: { stopPropagation: () => void }) {
  event.stopPropagation();
}

export function WorkLogDetails({
  children,
  kind = "text",
  followLive = false,
}: {
  children: ReactNode;
  kind?: WorkLogDetailsKind;
  followLive?: boolean;
}) {
  const { scrollerRef, handleScroll } = useFollowLiveScroll(followLive);
  return (
    <div
      ref={scrollerRef}
      onScroll={handleScroll}
      className={cn("cursor-auto", detailsClassNames[kind])}
      onClick={stopPropagation}
      onPointerDown={stopPropagation}
    >
      {children}
    </div>
  );
}
