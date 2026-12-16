import { KeyRoundIcon } from "lucide-react";

import type { Item, SecretCard } from "~/api/types";
import { SecretCardPending } from "~/api/types";
import { CardActions } from "~/features/cards/card-actions";
import { CardButton } from "~/features/cards/card-button";
import { secretCardStatus } from "~/features/cards/card-labels";
import { CardShell } from "~/features/cards/card-shell";
import { CardStatus } from "~/features/cards/card-status";
import { CardWaiting } from "~/features/cards/card-waiting";
import { useAnswerSecretCard } from "~/features/cards/use-answer-secret-card";
import { useWaitingForOwner } from "~/features/cards/use-waiting-for-owner";

export function SecretUseCard({ card, secret }: { card: Item; secret: SecretCard }) {
  const answering = useAnswerSecretCard(card.id, card.sessionId, secret.secret);
  const waiting = useWaitingForOwner(secret.botId);
  const pending = secret.state === SecretCardPending;
  const status = secretCardStatus(secret);

  return (
    <CardShell
      label={pending ? "Secret request" : "Settled secret request"}
      kind="secret"
      text={card.text}
      botId={secret.botId}
      sessionId={card.sessionId}
      settled={!pending}
      wide={pending}
      icon={<KeyRoundIcon aria-hidden className="size-4 shrink-0 text-muted-foreground" />}
      trailing={
        pending && waiting !== null ? (
          <CardWaiting text={waiting} />
        ) : pending ? (
          <CardActions stacked>
            <CardButton disabled={answering.busy} onClick={answering.reject}>
              Reject
            </CardButton>
            <CardButton disabled={answering.busy} onClick={() => answering.approve(true)}>
              Always for this bot
            </CardButton>
            <CardButton primary disabled={answering.busy} onClick={() => answering.approve(false)}>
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
