import type { Bot } from "~/api/types";
import { Switch } from "~/components/ui/switch";
import { ThreadChoiceToggle } from "~/features/threads/thread-choice-toggle";
import { useThreadSettings } from "~/features/threads/use-thread-settings";

const openChoices = [
  { value: 1, label: "1" },
  { value: 3, label: "3" },
  { value: 5, label: "5" },
];

const closeChoices = [
  { value: 1, label: "1 day" },
  { value: 7, label: "7 days" },
  { value: 0, label: "Never" },
];

export function ThreadSettingsOption({ bot }: { bot: Bot }) {
  const threads = useThreadSettings(bot);

  return (
    <div className="flex flex-col gap-3 rounded-md border border-border px-3 py-2.5">
      <label className="flex cursor-pointer items-center justify-between gap-3">
        <span className="text-sm font-medium text-foreground">Ask before starting a thread</span>
        <Switch
          checked={threads.settings.askFirst}
          onCheckedChange={(checked) => void threads.change({ askFirst: checked })}
        />
      </label>
      <div className="flex items-center justify-between gap-3">
        <span className="text-sm text-foreground">Open threads at once</span>
        <ThreadChoiceToggle
          label="Open threads at once"
          choices={openChoices}
          value={threads.settings.maxOpen}
          onChange={(maxOpen) => void threads.change({ maxOpen })}
        />
      </div>
      <div className="flex items-center justify-between gap-3">
        <span className="text-sm text-foreground">Close ready threads after</span>
        <ThreadChoiceToggle
          label="Close ready threads after"
          choices={closeChoices}
          value={threads.settings.closeReadyDays}
          onChange={(closeReadyDays) => void threads.change({ closeReadyDays })}
        />
      </div>
      {threads.error ? (
        <p role="alert" className="text-xs text-destructive-foreground">
          {threads.error}
        </p>
      ) : null}
    </div>
  );
}
