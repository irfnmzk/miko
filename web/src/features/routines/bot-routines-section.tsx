import type { Bot } from "~/api/types";
import { DetailsPlaceholder } from "~/features/bots/details-placeholder";
import { DetailsSection } from "~/features/bots/details-section";
import { RoutineRow } from "~/features/routines/routine-row";
import { useBotRoutines } from "~/features/routines/use-bot-routines";

export function BotRoutinesSection({ bot }: { bot: Bot }) {
  const routines = useBotRoutines(bot.id);

  return (
    <DetailsSection title="Routines">
      {routines === null || routines.length === 0 ? (
        <DetailsPlaceholder>{`No routines yet. Ask ${bot.name} in chat to do something on a schedule.`}</DetailsPlaceholder>
      ) : (
        <ul className="-mx-2 flex flex-col">
          {routines.map((routine) => (
            <RoutineRow key={routine.id} routine={routine} />
          ))}
        </ul>
      )}
    </DetailsSection>
  );
}
