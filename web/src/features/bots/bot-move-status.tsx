import type { BotMove, Computer } from "~/api/types";
import { MoveFailed } from "~/api/types";
import { Button } from "~/components/ui/button";
import { Spinner } from "~/components/ui/spinner";
import { moveProgressText } from "~/features/bots/move-text";

export function BotMoveStatus({
  move,
  computers,
  onForce,
  onDismiss,
}: {
  move: BotMove;
  computers: Computer[];
  onForce: () => void;
  onDismiss: () => void;
}) {
  if (move.step !== MoveFailed) {
    return (
      <p role="status" className="flex items-start gap-2 text-xs text-muted-foreground">
        <Spinner className="mt-0.5 size-3 shrink-0" />
        <span>{moveProgressText(move, computers)}</span>
      </p>
    );
  }
  return (
    <div role="alert" className="flex flex-col items-start gap-2">
      <p className="text-xs text-destructive-foreground">{move.error}</p>
      <div className="flex gap-2">
        {move.canForce ? (
          <Button type="button" size="xs" variant="outline" onClick={onForce}>
            Move anyway
          </Button>
        ) : null}
        <Button type="button" size="xs" variant="ghost" onClick={onDismiss}>
          Dismiss
        </Button>
      </div>
    </div>
  );
}
