import type { Bot } from "~/api/types";
import { BotIdentitySection } from "~/features/bots/bot-identity-section";
import { DetailsSection } from "~/features/bots/details-section";

function Placeholder({ children }: { children: string }) {
  return (
    <p className="rounded-lg border border-dashed border-border px-3 py-4 text-center text-xs text-muted-foreground">
      {children}
    </p>
  );
}

export function BotOverview({ bot }: { bot: Bot }) {
  return (
    <>
      <BotIdentitySection bot={bot} />
      <DetailsSection title="Computer">
        <Placeholder>The bot's own computer will show here.</Placeholder>
      </DetailsSection>
      <DetailsSection title="Routines">
        <Placeholder>{`No routines yet. Ask ${bot.name} in chat to do something on a schedule.`}</Placeholder>
      </DetailsSection>
    </>
  );
}
