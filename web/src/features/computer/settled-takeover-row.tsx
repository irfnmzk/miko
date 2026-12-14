import { MonitorIcon } from "lucide-react";

import type { Item } from "~/api/types";
import { WorkLogRow } from "~/features/chat/work-log-row";
import { settledTakeoverLabel } from "~/features/computer/pending-takeover";

export function SettledTakeoverRow({ request }: { request: Item }) {
  return (
    <WorkLogRow
      wrapLabel
      icon={
        <span className="flex size-4 items-center justify-center text-icon-muted">
          <MonitorIcon aria-hidden className="block size-4 shrink-0 stroke-2" />
        </span>
      }
      label={
        <span className="wrap-anywhere">
          Computer · {settledTakeoverLabel(request)}: {request.text}
        </span>
      }
    />
  );
}
