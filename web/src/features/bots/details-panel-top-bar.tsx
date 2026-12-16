import { DetailsToggle } from "~/features/bots/details-toggle";

export function DetailsPanelTopBar() {
  return (
    <div className="flex h-[var(--workspace-topbar-height)] min-h-[var(--workspace-topbar-height)] shrink-0 items-center pt-[var(--workspace-controls-top)] pl-3">
      <span className="flex max-md:hidden">
        <DetailsToggle />
      </span>
    </div>
  );
}
