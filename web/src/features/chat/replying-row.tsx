import { Spinner } from "~/components/ui/spinner";
import { botBubbleClassName } from "~/features/chat/bot-bubble-classes";
import { cn } from "~/lib/utils";

export function ReplyingRow({
  activity,
  step,
  place,
}: {
  activity: string;
  step: string;
  place: string;
}) {
  return (
    <div className="flex min-w-0 flex-col items-start">
      <div
        className={cn(botBubbleClassName, "flex items-center gap-2 text-sm text-muted-foreground")}
        data-replying-bubble=""
      >
        <Spinner size="sm" className="shrink-0" />
        <span role="status" className="min-w-0 truncate">{`${activity}…`}</span>
        {place === "" ? null : (
          <span className="shrink-0 text-muted-foreground/80">· in {place}</span>
        )}
        {step === "" ? null : (
          <span className="shrink-0 tabular-nums text-muted-foreground/80">· {step}</span>
        )}
      </div>
    </div>
  );
}
