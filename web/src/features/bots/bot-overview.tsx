import type { Bot } from "~/api/types";
import { BotIdentitySection } from "~/features/bots/bot-identity-section";
import { BotPagesSection } from "~/features/bots/bot-pages-section";
import { DetailsPlaceholder } from "~/features/bots/details-placeholder";
import { DetailsSection } from "~/features/bots/details-section";
import { BotComputerPreview } from "~/features/computer/bot-computer-preview";

export function BotOverview({ bot }: { bot: Bot }) {
  return (
    <>
      <BotIdentitySection bot={bot} />
      <DetailsSection title="Computer">
        <BotComputerPreview bot={bot} />
      </DetailsSection>
      <DetailsSection title="Routines">
        <DetailsPlaceholder>{`No routines yet. Ask ${bot.name} in chat to do something on a schedule.`}</DetailsPlaceholder>
      </DetailsSection>
      <BotPagesSection bot={bot} />
    </>
  );
}
