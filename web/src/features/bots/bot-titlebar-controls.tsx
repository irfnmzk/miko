import { DetailsToggle } from "~/features/bots/details-toggle";
import { cn } from "~/lib/utils";
import { useBotDetailsStore } from "~/state/bot-details-store";

export function BotTitlebarControls() {
  const open = useBotDetailsStore((state) => state.open);

  return (
    <div
      className={cn(
        "absolute top-[var(--workspace-controls-top)] right-[calc(env(safe-area-inset-right)+0.75rem+var(--window-controls-width))] z-[52] flex h-[var(--workspace-topbar-height)] items-center gap-1",
        open && "md:hidden",
      )}
      data-workspace-titlebar-controls
    >
      <DetailsToggle />
    </div>
  );
}
