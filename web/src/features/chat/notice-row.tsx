import { CircleStopIcon } from "lucide-react";

import { WorkLogRow } from "~/features/chat/work-log-row";

export function NoticeRow({ text }: { text: string }) {
  return (
    <WorkLogRow
      wrapLabel
      icon={
        <span className="flex size-4 items-center justify-center text-icon-muted">
          <CircleStopIcon aria-hidden className="block size-4 shrink-0 stroke-2" />
        </span>
      }
      label={<span className="wrap-anywhere">{text}</span>}
    />
  );
}
