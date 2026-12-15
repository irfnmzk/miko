import type { Item } from "~/api/types";
import { CardActions } from "~/features/cards/card-actions";
import { CardButton } from "~/features/cards/card-button";
import { chosenApproval } from "~/features/cards/card-labels";
import { CardShell } from "~/features/cards/card-shell";
import { CardStatus } from "~/features/cards/card-status";
import { useAnswerCard } from "~/features/cards/use-answer-card";

export function ApprovalCard({ card }: { card: Item }) {
  const { answering, answer } = useAnswerCard(card);
  const chosen = chosenApproval(card);
  const settled = chosen !== null;

  return (
    <CardShell
      label={settled ? "Settled approval" : "Approval needed"}
      kind="approval"
      text={card.text}
      botId={card.card?.botId ?? ""}
      sessionId={card.sessionId}
      settled={settled}
    >
      {chosen === "allow" ? <CardStatus kind="positive" text="Allowed" /> : null}
      {chosen === "deny" ? <CardStatus kind="negative" text="Denied" /> : null}
      {settled ? null : (
        <CardActions>
          <CardButton primary disabled={answering} onClick={() => answer("allow")}>
            Allow
          </CardButton>
          <CardButton disabled={answering} onClick={() => answer("deny")}>
            Deny
          </CardButton>
        </CardActions>
      )}
    </CardShell>
  );
}
