import { ArrowLeftIcon, SettingsIcon, XIcon } from "lucide-react";

import type { Bot } from "~/api/types";
import { Button } from "~/components/ui/button";
import { ResizeHandle } from "~/components/ui/resize-handle";
import { ScrollArea } from "~/components/ui/scroll-area";
import { BotOverview } from "~/features/bots/bot-overview";
import { BotSettingsView } from "~/features/bots/bot-settings-section";
import { useRightPanelWidth } from "~/features/panel/use-right-panel-width";
import { mobileFullScreenPanelClassName } from "~/lib/mobile-panel";
import { resizableWidthProperty } from "~/lib/use-resizable-width";
import { cn } from "~/lib/utils";
import { closeBotDetails, showBotDetailsView, useBotDetailsStore } from "~/state/bot-details-store";

const detailsPanelWidth = { storageKey: "miko.botDetailsWidth", defaultWidth: 380 };

export function BotDetailsPanel({ bot }: { bot: Bot }) {
  const panelWidth = useRightPanelWidth(detailsPanelWidth);
  const view = useBotDetailsStore((state) => state.view);

  return (
    <aside
      ref={panelWidth.observeRow}
      aria-label="Bot details"
      className={cn(
        "relative flex h-full min-h-0 min-w-0 max-w-full shrink-0 flex-col self-stretch border-l border-border bg-background",
        mobileFullScreenPanelClassName,
      )}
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
      <div className="flex h-[var(--workspace-topbar-height)] min-h-[var(--workspace-topbar-height)] shrink-0 items-center gap-1 px-3">
        {view === "settings" ? (
          <>
            <Button
              size="icon-xs"
              variant="ghost-muted"
              aria-label="Back"
              onClick={() => showBotDetailsView("main")}
            >
              <ArrowLeftIcon />
            </Button>
            <h2 className="min-w-0 flex-1 truncate text-sm font-medium text-foreground">
              Settings
            </h2>
          </>
        ) : (
          <>
            <div className="flex-1" />
            <Button
              size="icon-xs"
              variant="ghost-muted"
              aria-label="Bot settings"
              onClick={() => showBotDetailsView("settings")}
            >
              <SettingsIcon />
            </Button>
          </>
        )}
        <Button
          size="icon-xs"
          variant="ghost-muted"
          aria-label="Close details"
          onClick={closeBotDetails}
        >
          <XIcon />
        </Button>
      </div>
      <ScrollArea scrollFade className="min-h-0 flex-1">
        {view === "settings" ? <BotSettingsView bot={bot} /> : <BotOverview bot={bot} />}
      </ScrollArea>
    </aside>
  );
}
