import { CloseDetailsButton } from "~/features/bots/close-details-button";

export function DetailsPanelTopBar() {
  return (
    <div
      data-window-controls-clearance
      className="flex h-[var(--workspace-topbar-height)] min-h-[var(--workspace-topbar-height)] shrink-0 items-center gap-2 pt-[var(--workspace-controls-top)] pr-3 pl-4"
    >
      <h2 className="min-w-0 flex-1 truncate text-heading text-foreground">Details</h2>
      <CloseDetailsButton />
    </div>
  );
}
