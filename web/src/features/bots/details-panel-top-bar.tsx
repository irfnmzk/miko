export function DetailsPanelTopBar() {
  return (
    <div className="flex h-[var(--workspace-topbar-height)] min-h-[var(--workspace-topbar-height)] shrink-0 items-center pt-[var(--workspace-controls-top)] pr-[calc(0.75rem+var(--window-controls-width)+var(--titlebar-toggle-width))] pl-4">
      <h2 className="min-w-0 flex-1 truncate text-heading text-foreground">Details</h2>
    </div>
  );
}
