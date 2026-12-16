import { useState } from "react";

import type { Item } from "~/api/types";
import { CardPending } from "~/api/types";
import { CardActions } from "~/features/cards/card-actions";
import { CardButton } from "~/features/cards/card-button";
import { cardButtonClassName } from "~/features/cards/card-button-classes";
import { signInCardStatus } from "~/features/cards/card-labels";
import { CardShell } from "~/features/cards/card-shell";
import { CardStatus } from "~/features/cards/card-status";
import { useAnswerCard } from "~/features/cards/use-answer-card";
import { CardWaiting } from "~/features/cards/card-waiting";
import { useWaitingForOwner } from "~/features/cards/use-waiting-for-owner";

export function SignInCard({ card }: { card: Item }) {
  const { answering, answer } = useAnswerCard(card);
  const [opened, setOpened] = useState(false);
  const link = card.card?.signIn;
  const pending = card.card?.state === CardPending;
  const status = signInCardStatus(card.card?.state);
  const waiting = useWaitingForOwner(card.card?.botId ?? "");

  return (
    <CardShell
      label={pending ? "Sign-in needed" : "Settled sign-in"}
      kind="sign-in"
      text={card.text}
      botId={card.card?.botId ?? ""}
      sessionId={card.sessionId}
      settled={!pending}
      note={link?.domain}
      trailing={
        pending && waiting !== null ? (
          <CardWaiting text={waiting} />
        ) : pending && link ? (
          <CardActions>
            <CardButton disabled={answering} onClick={() => answer("skip")}>
              Skip
            </CardButton>
            {opened ? (
              <CardButton primary disabled={answering} onClick={() => answer("done")}>
                Done
              </CardButton>
            ) : (
              <a
                href={link.url}
                target="_blank"
                rel="noopener noreferrer"
                className={cardButtonClassName(true)}
                onClick={() => setOpened(true)}
              >
                Sign in
              </a>
            )}
          </CardActions>
        ) : status ? (
          <CardStatus inline kind={status.kind} text={status.text} />
        ) : undefined
      }
    />
  );
}
