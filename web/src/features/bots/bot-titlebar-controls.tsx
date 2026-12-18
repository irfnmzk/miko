import { DetailsToggle } from "~/features/bots/details-toggle";

export function BotTitlebarControls() {
  return (
    <div
      className="absolute top-[var(--workspace-controls-top)] right-[calc(env(safe-area-inset-right)+0.75rem+var(--window-controls-width))] z-[52] flex h-[var(--workspace-topbar-height)] items-center gap-1"
      data-workspace-titlebar-controls
    >
      <DetailsToggle />
    </div>
  );
}
