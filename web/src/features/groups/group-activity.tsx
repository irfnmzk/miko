import { Spinner } from "~/components/ui/spinner";
import { BotAvatar } from "~/features/bots/bot-avatar";
import type { GroupActivityLine } from "~/features/groups/group-members";

function stateText(line: GroupActivityLine): string {
  if (line.state === "working") return "is working…";
  return "will answer when it finishes its current work";
}

export function GroupActivity({ lines }: { lines: GroupActivityLine[] }) {
  if (lines.length === 0) return null;
  return (
    <ul className="flex flex-col gap-1 px-3 pb-2" aria-live="polite" aria-label="Who is working">
      {lines.map((line) => (
        <li
          key={line.bot.id}
          className="flex min-w-0 items-center gap-2 text-xs text-muted-foreground"
        >
          <BotAvatar bot={line.bot} className="size-4" />
          <span className="min-w-0 truncate">
            <span className="font-medium text-foreground">{line.bot.name}</span> {stateText(line)}
          </span>
          {line.state === "working" ? (
            <Spinner size="xs" className="shrink-0 text-icon-muted" />
          ) : null}
        </li>
      ))}
    </ul>
  );
}
