import type { Bot } from "~/api/types";
import { BotActivityOption } from "~/features/bots/bot-activity-option";
import { BotComputerField } from "~/features/bots/bot-computer-field";
import { BotStorageRow } from "~/features/bots/bot-storage-row";
import { BotIdentitySection } from "~/features/bots/bot-identity-section";
import { BotJobSection } from "~/features/bots/bot-job-section";
import { ThreadSettingsOption } from "~/features/threads/thread-settings-option";
import { BotAlwaysAllowOption } from "~/features/vault/bot-always-allow-option";

export function BotSettingsSections({ bot }: { bot: Bot }) {
  return (
    <>
      <BotIdentitySection bot={bot} />
      <BotJobSection bot={bot} />
      <BotComputerField bot={bot} />
      <BotStorageRow bot={bot} />
      <BotAlwaysAllowOption bot={bot} />
      <ThreadSettingsOption bot={bot} />
      <BotActivityOption />
    </>
  );
}
