import type { Bot } from "~/api/types";
import { DetailsPlaceholder } from "~/features/bots/details-placeholder";
import { DetailsSection } from "~/features/bots/details-section";
import { useBotWatchers } from "~/features/watchers/use-bot-watchers";
import { WatcherRow } from "~/features/watchers/watcher-row";

export function BotWatchersSection({ bot }: { bot: Bot }) {
  const watchers = useBotWatchers(bot.id);

  return (
    <DetailsSection title="Watchers">
      {watchers === null || watchers.length === 0 ? (
        <DetailsPlaceholder>{`No watchers yet. Ask ${bot.name} to tell you when something happens.`}</DetailsPlaceholder>
      ) : (
        <ul className="-mx-2 flex flex-col">
          {watchers.map((watcher) => (
            <WatcherRow key={watcher.id} watcher={watcher} />
          ))}
        </ul>
      )}
    </DetailsSection>
  );
}
