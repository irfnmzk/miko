import { activeTab, browserStatusLabel } from "~/features/computer/browser-state";
import { BrowserClosed } from "~/features/computer/browser-closed";
import { BrowserPage } from "~/features/computer/browser-page";
import { BrowserTabStrip } from "~/features/computer/browser-tab-strip";
import { BrowserToolbar } from "~/features/computer/browser-toolbar";
import { useBotBrowser } from "~/features/computer/use-bot-browser";

export function BotBrowserPane({ botId }: { botId: string }) {
  const browser = useBotBrowser(botId);
  const { state } = browser;

  if (state.closed) {
    return <BrowserClosed botId={botId} onStarted={browser.reconnectNow} />;
  }

  return (
    <div className="absolute inset-0 flex flex-col">
      <div className="shrink-0 border-b border-border bg-background">
        <BrowserTabStrip tabs={state.tabs} send={browser.send} />
        <BrowserToolbar
          botId={botId}
          url={activeTab(state.tabs)?.url ?? ""}
          visible={state.visible}
          send={browser.send}
        />
        {state.error ? (
          <p role="alert" className="px-3 pb-1.5 text-xs text-destructive-foreground">
            {state.error}
          </p>
        ) : null}
      </div>
      <div className="relative min-h-0 flex-1">
        <BrowserPage
          frame={state.frame}
          statusLabel={browserStatusLabel(browser.status, state)}
          send={browser.send}
        />
      </div>
    </div>
  );
}
