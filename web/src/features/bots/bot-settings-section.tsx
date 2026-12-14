import { Trash2Icon } from "lucide-react";

import type { Bot } from "~/api/types";
import { Button } from "~/components/ui/button";
import { Switch } from "~/components/ui/switch";
import { BotIdentitySection } from "~/features/bots/bot-identity-section";
import { BotJobSection } from "~/features/bots/bot-job-section";
import { DetailsSection } from "~/features/bots/details-section";
import { setShowBotActivity, useBotActivityStore } from "~/state/bot-activity-store";
import { openDeleteBotDialog } from "~/state/bot-dialogs-store";

export function BotSettingsView({ bot }: { bot: Bot }) {
  const showActivity = useBotActivityStore((state) => state.show);

  return (
    <>
      <BotIdentitySection bot={bot} />
      <BotJobSection bot={bot} />
      <DetailsSection title="Chat">
        <label className="flex min-h-7 min-w-0 cursor-pointer items-center gap-3">
          <span className="min-w-0 flex-1 truncate text-sm text-foreground">Show bot activity</span>
          <Switch checked={showActivity} onCheckedChange={setShowBotActivity} />
        </label>
      </DetailsSection>
      <div className="border-t border-border/60 px-4 py-4">
        <Button size="sm" variant="destructive-outline" onClick={() => openDeleteBotDialog(bot)}>
          <Trash2Icon />
          Delete bot
        </Button>
      </div>
    </>
  );
}
