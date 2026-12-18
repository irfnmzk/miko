import { PlusIcon } from "lucide-react";

import type { BrowserInput, BrowserTab } from "~/api/types";
import { BrowserInputCloseTab, BrowserInputNewTab, BrowserInputSelectTab } from "~/api/types";
import { Button } from "~/components/ui/button";
import { BrowserTabButton } from "~/features/computer/browser-tab-button";

export function BrowserTabStrip({
  tabs,
  send,
}: {
  tabs: BrowserTab[];
  send: (input: BrowserInput) => void;
}) {
  return (
    <div className="flex min-w-0 items-center gap-1 overflow-x-auto px-2 pt-1.5">
      {tabs.map((tab) => (
        <BrowserTabButton
          key={tab.id}
          tab={tab}
          onSelect={() => send({ type: BrowserInputSelectTab, tabId: tab.id })}
          onClose={() => send({ type: BrowserInputCloseTab, tabId: tab.id })}
        />
      ))}
      <Button
        size="icon-xs"
        variant="ghost-muted"
        aria-label="New tab"
        onClick={() => send({ type: BrowserInputNewTab })}
      >
        <PlusIcon />
      </Button>
    </div>
  );
}
