import type { ReactNode } from "react";

export function FileSurfaceNotice({
  children,
  actions,
}: {
  children: ReactNode;
  actions?: ReactNode;
}) {
  return (
    <div
      role="status"
      className="flex shrink-0 items-center gap-2 border-b border-warning/20 bg-warning-surface px-3 py-1.5 text-2xs text-warning-foreground"
    >
      <span className="min-w-0 flex-1">{children}</span>
      {actions ? <div className="flex shrink-0 items-center gap-1">{actions}</div> : null}
    </div>
  );
}
