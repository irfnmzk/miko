import type { Bot } from "~/api/types";
import { BotPagesSection } from "~/features/bots/bot-pages-section";
import { DetailsSection } from "~/features/bots/details-section";
import { BotComputerPreview } from "~/features/computer/bot-computer-preview";
import { NeedsYouSection } from "~/features/needs-you/needs-you-section";
import { BotRoutinesSection } from "~/features/routines/bot-routines-section";
import { BotWatchersSection } from "~/features/watchers/bot-watchers-section";

export function BotOverview({ bot }: { bot: Bot }) {
  return (
    <>
      <NeedsYouSection waiting={bot.waiting} botId={bot.id} showGroup />
      <DetailsSection title="Computer">
        <BotComputerPreview bot={bot} />
      </DetailsSection>
      <BotRoutinesSection bot={bot} />
      <BotWatchersSection bot={bot} />
      <BotPagesSection bot={bot} />
    </>
  );
}
