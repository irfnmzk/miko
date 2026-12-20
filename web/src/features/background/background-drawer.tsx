import { ChevronDownIcon, TerminalIcon } from "lucide-react";

import type { BackgroundCommand } from "~/api/types";
import { BackgroundCommandRow } from "~/features/background/background-command-row";
import { backgroundCountText, longestRunningText } from "~/features/background/background-summary";
import { useBackgroundCommands } from "~/features/background/use-background-commands";
import { ComposerBannerSurface } from "~/features/composer/composer-banner-surface";
import { useNow } from "~/lib/use-now";
import { cn } from "~/lib/utils";

export function BackgroundDrawer({
  sessionId,
  commands,
}: {
  sessionId: string;
  commands: readonly BackgroundCommand[];
}) {
  const now = useNow(1_000);
  const drawer = useBackgroundCommands(sessionId);

  return (
    <ComposerBannerSurface
      className={cn(
        "flex w-full flex-col overflow-hidden pb-(--chat-composer-attachment-overlap)",
        "dark:supports-[(backdrop-filter:blur(1px))_or_(-webkit-backdrop-filter:blur(1px))]:before:bg-(--chat-composer-attached-surface)/(--glass-opacity)",
      )}
      data-composer-background-drawer="true"
    >
      <button
        type="button"
        className="flex cursor-pointer items-center gap-2 px-4 pt-2.5 pb-2 text-left"
        aria-expanded={drawer.open}
        onClick={drawer.toggle}
      >
        <TerminalIcon className="size-3.5 shrink-0 text-muted-foreground" aria-hidden="true" />
        <span className="font-medium text-xs">{backgroundCountText(commands)}</span>
        <span className="text-secondary-label text-xs tabular-nums">
          {longestRunningText(commands, now)}
        </span>
        <ChevronDownIcon
          className={cn(
            "ms-auto size-3.5 text-muted-foreground transition-transform",
            drawer.open && "rotate-180",
          )}
          aria-hidden="true"
        />
      </button>
      {drawer.open ? (
        <ul className="max-h-48 overflow-y-auto px-2 pb-1">
          {commands.map((command) => (
            <BackgroundCommandRow
              key={command.id}
              command={command}
              now={now}
              stopping={drawer.stopping.has(command.id)}
              onStop={() => void drawer.stop(command.id)}
            />
          ))}
        </ul>
      ) : null}
    </ComposerBannerSurface>
  );
}
