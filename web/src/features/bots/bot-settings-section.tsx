import type { Bot } from "~/api/types";
import { BotActivityOption } from "~/features/bots/bot-activity-option";
import { BotIdentitySection } from "~/features/bots/bot-identity-section";
import { BotJobSection } from "~/features/bots/bot-job-section";

export function BotSettingsSections({ bot }: { bot: Bot }) {
  return (
    <>
      <BotIdentitySection bot={bot} />
      <BotJobSection bot={bot} />
      <BotActivityOption />
    </>
  );
}
