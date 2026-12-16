import { BoxIcon } from "lucide-react";

import type { Item } from "~/api/types";
import { ComputerCardPending } from "~/api/types";
import { CardActions } from "~/features/cards/card-actions";
import { CardButton } from "~/features/cards/card-button";
import { computerCardStatus } from "~/features/cards/card-labels";
import { CardShell } from "~/features/cards/card-shell";
import { CardStatus } from "~/features/cards/card-status";
import { useAnswerComputerCard } from "~/features/cards/use-answer-computer-card";
import { CardWaiting } from "~/features/cards/card-waiting";
import { useWaitingForOwner } from "~/features/cards/use-waiting-for-owner";

export function ComputerCard({ card }: { card: Item }) {
  const computer = card.computer;
  const answering = useAnswerComputerCard(computer?.requestId ?? "", card.sessionId);
  const waiting = useWaitingForOwner(computer?.botId ?? "");
  if (computer === undefined) return null;
  const pending = computer.state === ComputerCardPending;
  const status = computerCardStatus(computer);

  return (
    <CardShell
      label={pending ? "Computer request" : "Settled computer request"}
      kind="computer"
      text={card.text}
      botId={computer.botId}
      sessionId={card.sessionId}
      settled={!pending}
      icon={<BoxIcon aria-hidden className="size-4 shrink-0 text-muted-foreground" />}
      trailing={
        pending && waiting !== null ? (
          <CardWaiting text={waiting} />
        ) : pending ? (
          <CardActions>
            <CardButton disabled={answering.busy} onClick={answering.reject}>
              Reject
            </CardButton>
            <CardButton primary disabled={answering.busy} onClick={answering.approve}>
              Approve
            </CardButton>
          </CardActions>
        ) : status ? (
          <CardStatus inline kind={status.kind} text={status.text} />
        ) : undefined
      }
    />
  );
}
