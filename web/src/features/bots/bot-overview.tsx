import type { Bot } from "~/api/types";
import { BotPagesSection } from "~/features/bots/bot-pages-section";
import { DetailsSection } from "~/features/bots/details-section";
import { BotComputerPreview } from "~/features/computer/bot-computer-preview";
import { BotRoutinesSection } from "~/features/routines/bot-routines-section";

export function BotOverview({ bot }: { bot: Bot }) {
  return (
    <>
      <DetailsSection title="Computer">
        <BotComputerPreview bot={bot} />
      </DetailsSection>
      <BotRoutinesSection bot={bot} />
      <BotPagesSection bot={bot} />
    </>
  );
}
