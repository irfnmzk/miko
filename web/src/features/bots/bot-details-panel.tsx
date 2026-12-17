import type { Bot } from "~/api/types";
import { ResizeHandle } from "~/components/ui/resize-handle";
import { ScrollArea } from "~/components/ui/scroll-area";
import { DetailsPanelTopBar } from "~/features/bots/details-panel-top-bar";
import { BotOverview } from "~/features/bots/bot-overview";
import { useSidePanelMotion } from "~/features/panel/side-panel-context";
import { useRightPanelWidth } from "~/features/panel/use-right-panel-width";
import { mobileFullScreenPanelClassName } from "~/lib/mobile-panel";
import { resizableWidthProperty } from "~/lib/use-resizable-width";
import { cn } from "~/lib/utils";

const detailsPanelWidth = { storageKey: "miko.botDetailsWidth", defaultWidth: 380 };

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
      <ScrollArea scrollFade className="min-h-0 flex-1">
        <BotOverview bot={bot} />
      </ScrollArea>
    </aside>
  );
}
