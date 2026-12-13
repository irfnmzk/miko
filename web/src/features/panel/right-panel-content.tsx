import type { ReactNode } from "react";

import { cn } from "~/lib/utils";

export function RightPanelContent({
  visible,
  children,
}: {
  visible: boolean;
  children: ReactNode;
}) {
  return (
    <div
      role="tabpanel"
      className={cn("min-h-0 min-w-0 flex-1 flex-col", visible ? "flex" : "hidden")}
    >
      {children}
    </div>
  );
}
