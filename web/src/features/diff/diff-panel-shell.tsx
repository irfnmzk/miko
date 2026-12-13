import type { ReactNode } from "react";

export function DiffPanelShell({ header, children }: { header: ReactNode; children: ReactNode }) {
  return (
    <div
      className="flex h-full w-[42vw] min-w-[360px] max-w-[560px] shrink-0 flex-col border-l border-border bg-background"
      data-diff-panel
    >
      <div className="@container/diff-header flex h-[var(--workspace-topbar-height)] shrink-0 items-center justify-between gap-2 border-b border-border px-4">
        {header}
      </div>
      {children}
    </div>
  );
}
