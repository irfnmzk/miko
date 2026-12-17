import type { Bot } from "~/api/types";
import { DetailsPlaceholder } from "~/features/bots/details-placeholder";
import { DetailsSection } from "~/features/bots/details-section";
import { RoutineRow } from "~/features/routines/routine-row";
import { useBotRoutines } from "~/features/routines/use-bot-routines";
import { useBotWatchers } from "~/features/watchers/use-bot-watchers";
import { WatcherRow } from "~/features/watchers/watcher-row";

export function BotRoutinesSection({ bot }: { bot: Bot }) {
  const routines = useBotRoutines(bot.id) ?? [];
  const watchers = useBotWatchers(bot.id) ?? [];

  return (
    <DetailsSection title="Routines">
      {routines.length === 0 && watchers.length === 0 ? (
        <DetailsPlaceholder>{`Nothing yet. Ask ${bot.name} to do something on a schedule or tell you when something happens.`}</DetailsPlaceholder>
      ) : (
        <ul className="-mx-2 flex flex-col">
          {routines.map((routine) => (
            <RoutineRow key={routine.id} routine={routine} />
          ))}
          {watchers.map((watcher) => (
            <WatcherRow key={watcher.id} watcher={watcher} />
          ))}
        </ul>
      )}
    </DetailsSection>
  );
}
