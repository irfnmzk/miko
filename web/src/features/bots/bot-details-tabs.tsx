import { Tabs } from "@base-ui/react/tabs";

import type { Bot } from "~/api/types";
import { ScrollArea } from "~/components/ui/scroll-area";
import { BotOverview } from "~/features/bots/bot-overview";
import { detailsTabClassName } from "~/features/bots/details-tab-classes";
import { NeedsYouSection } from "~/features/needs-you/needs-you-section";
import { BotTaskBoard } from "~/features/tasks/bot-task-board";
import { useOpenTaskCount } from "~/features/tasks/use-open-task-count";

export function BotDetailsTabs({ bot }: { bot: Bot }) {
  const openCount = useOpenTaskCount(bot.id);

  return (
    <Tabs.Root defaultValue="tasks" className="flex min-h-0 flex-1 flex-col">
      <Tabs.List aria-label="Details" className="flex shrink-0 items-center gap-1 px-4 pb-3">
        <Tabs.Tab value="tasks" className={detailsTabClassName}>
          Tasks
          {openCount === 0 ? null : (
            <span className="text-xs text-muted-foreground tabular-nums">{openCount}</span>
          )}
        </Tabs.Tab>
        <Tabs.Tab value="bot" className={detailsTabClassName}>
          Bot
        </Tabs.Tab>
      </Tabs.List>
      <ScrollArea scrollFade className="min-h-0 flex-1">
        <Tabs.Panel value="tasks" className="outline-none">
          <NeedsYouSection waiting={bot.waiting} botId={bot.id} showGroup />
          <BotTaskBoard bot={bot} />
        </Tabs.Panel>
        <Tabs.Panel value="bot" className="outline-none">
          <BotOverview bot={bot} />
        </Tabs.Panel>
      </ScrollArea>
    </Tabs.Root>
  );
}
