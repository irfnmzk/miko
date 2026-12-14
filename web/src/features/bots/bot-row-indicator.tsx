import { Spinner } from "~/components/ui/spinner";

export function BotRowIndicator({
  running,
  unread,
  needsYou = false,
}: {
  running: boolean;
  unread: boolean;
  needsYou?: boolean;
}) {
  if (needsYou) {
    return (
      <span
        role="img"
        aria-label="Needs you"
        title="Needs you"
        className="flex size-4 items-center"
      >
        <span className="mx-auto size-2 rounded-full bg-warning ring-2 ring-warning/25" />
      </span>
    );
  }
  if (running) {
    return (
      <span role="img" aria-label="Working" title="Working" className="flex size-4 items-center">
        <Spinner size="xs" className="mx-auto text-icon-muted" />
      </span>
    );
  }
  if (!unread) return null;
  return (
    <span role="img" aria-label="New reply" title="New reply" className="flex size-4 items-center">
      <span className="mx-auto size-2 rounded-full bg-info" />
    </span>
  );
}
