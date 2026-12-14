import { dayLabel, messageClock } from "~/lib/chat-time";

export function TimeRow({ date }: { date: string }) {
  const day = dayLabel(date);
  const clock = messageClock(date);
  return (
    <p
      role="separator"
      aria-label={`${day} ${clock}`}
      className="text-center text-xs text-muted-foreground"
    >
      <span className="font-medium">{day}</span> {clock}
    </p>
  );
}
