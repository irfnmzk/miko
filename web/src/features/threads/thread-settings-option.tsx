import type { Bot } from "~/api/types";
import { ThreadChoiceToggle } from "~/features/threads/thread-choice-toggle";
import { useThreadSettings } from "~/features/threads/use-thread-settings";

const closeChoices = [
  { value: 1, label: "1 day" },
  { value: 7, label: "7 days" },
  { value: 0, label: "Never" },
];

export function ThreadSettingsOption({ bot }: { bot: Bot }) {
  const threads = useThreadSettings(bot);

  return (
    <div className="flex flex-col gap-3 rounded-md border border-border px-3 py-2.5">
      <div className="flex items-center justify-between gap-3">
        <span className="text-sm text-foreground">Close tasks waiting on you after</span>
        <ThreadChoiceToggle
          label="Close tasks waiting on you after"
          choices={closeChoices}
          value={threads.settings.closeWaitingDays}
          onChange={(closeWaitingDays) => void threads.change({ closeWaitingDays })}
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
