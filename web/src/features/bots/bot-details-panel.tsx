import type { Bot } from "~/api/types";
import { ResizeHandle } from "~/components/ui/resize-handle";
import { DetailsPanelTopBar } from "~/features/bots/details-panel-top-bar";
import { BotDetailsTabs } from "~/features/bots/bot-details-tabs";
import { detailsPanelWidth } from "~/features/panel/details-panel-width";
import { useSidePanelMotion } from "~/features/panel/side-panel-context";
import { useRightPanelWidth } from "~/features/panel/use-right-panel-width";
import { mobileFullScreenPanelClassName } from "~/lib/mobile-panel";
import { resizableWidthProperty } from "~/lib/use-resizable-width";
import { cn } from "~/lib/utils";

export function BotDetailsPanel({ bot }: { bot: Bot }) {
  const panelWidth = useRightPanelWidth(detailsPanelWidth);
  const motion = useSidePanelMotion();

  return (
    <aside
      ref={panelWidth.observeRow}
      aria-label="Bot details"
      className={cn(
        "relative flex h-full min-h-0 min-w-0 max-w-full shrink-0 flex-col self-stretch border-l border-border bg-background",
        mobileFullScreenPanelClassName,
        motion.className,
      )}
      onAnimationEnd={motion.onAnimationEnd}
      style={{
        [resizableWidthProperty]: `${panelWidth.width}px`,
        width: `var(${resizableWidthProperty})`,
      }}
      data-right-panel
    >
      <ResizeHandle
        className="max-md:hidden"
        handlers={panelWidth.handlers}
        label="Resize panel"
        aria-valuenow={panelWidth.width}
        aria-valuemin={panelWidth.minWidth}
        aria-valuemax={panelWidth.maxWidth}
      />
      <DetailsPanelTopBar />
      <BotDetailsTabs bot={bot} />
    </aside>
  );
}
