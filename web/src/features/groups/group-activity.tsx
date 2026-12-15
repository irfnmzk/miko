import { Spinner } from "~/components/ui/spinner";
import { summarizeActivity } from "~/features/groups/group-activity-summary";
import { GroupAvatars } from "~/features/groups/group-avatars";
import type { GroupActivityLine } from "~/features/groups/group-members";

export function GroupActivity({ lines }: { lines: GroupActivityLine[] }) {
  const summaries = summarizeActivity(lines);
  if (summaries.length === 0) return null;
  return (
    <ul className="flex flex-col gap-1 px-3 pb-2" aria-live="polite" aria-label="Who is working">
      {summaries.map((summary) => (
        <li
          key={summary.state}
          className="flex min-w-0 items-center gap-2 text-xs text-muted-foreground"
        >
          <GroupAvatars
            members={summary.bots}
            className="-space-x-1.5"
            avatarClassName="size-4 ring-background"
          />
          <span className="min-w-0 truncate">
            <span className="font-medium text-foreground">{summary.names}</span> {summary.rest}
          </span>
          {summary.state === "working" ? (
            <Spinner size="xs" className="shrink-0 text-icon-muted" />
          ) : null}
        </li>
      ))}
    </ul>
  );
}
