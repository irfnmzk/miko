import { Switch } from "~/components/ui/switch";
import { setShowBotActivity, useBotActivityStore } from "~/state/bot-activity-store";

export function BotActivityOption() {
  const showActivity = useBotActivityStore((state) => state.show);

  return (
    <label className="flex cursor-pointer items-center justify-between gap-3 rounded-md border border-border px-3 py-2.5">
      <span className="min-w-0">
        <span className="block text-sm font-medium text-foreground">Show bot activity</span>
        <span className="mt-1 block text-xs leading-relaxed text-muted-foreground">
          A folded line under each reply with the tool calls and thinking behind it.
        </span>
      </span>
      <Switch checked={showActivity} onCheckedChange={setShowBotActivity} />
    </label>
  );
}
