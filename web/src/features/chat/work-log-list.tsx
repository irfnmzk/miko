import type { ReactNode } from "react";

import { WorkLogGroupedContext } from "~/features/chat/work-log-grouped-context";

export function WorkLogList({ children }: { children: ReactNode }) {
  return (
    <WorkLogGroupedContext value>
      <div className="flex min-w-0 flex-col ps-4">{children}</div>
    </WorkLogGroupedContext>
  );
}
