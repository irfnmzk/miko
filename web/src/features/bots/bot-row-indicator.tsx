import { rowBadgeOf } from "~/features/bots/row-badge";
import { RowBadgeIcon } from "~/features/bots/row-badge-icon";

export function BotRowIndicator({
  running,
  unread,
  needsYou = false,
}: {
  running: boolean;
  unread: boolean;
  needsYou?: boolean;
}) {
  const badge = rowBadgeOf({ running, unread, needsYou });
  if (badge === null) return null;
  return (
    <span className="flex size-4 items-center justify-center">
      <RowBadgeIcon badge={badge} />
    </span>
  );
}
