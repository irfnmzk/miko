import { Spinner } from "~/components/ui/spinner";

export function BotRowIndicator({ running, unread }: { running: boolean; unread: boolean }) {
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
