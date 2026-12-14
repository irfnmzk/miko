import type { Item } from "~/api/types";
import { CardButton } from "~/features/cards/card-button";
import { CardHeading } from "~/features/cards/card-heading";
import { CardShell } from "~/features/cards/card-shell";
import { CardText } from "~/features/cards/card-text";
import { useAnswerCard } from "~/features/cards/use-answer-card";

export function ApprovalCard({ card }: { card: Item }) {
  const { answering, answer } = useAnswerCard(card);

  return (
    <CardShell label="Approval needed" kind="approval">
      <CardHeading botId={card.card?.botId ?? ""} />
      <CardText title={card.text} />
      <div className="flex items-center justify-end gap-1">
        <CardButton disabled={answering} onClick={() => answer("deny")}>
          Deny
        </CardButton>
        <CardButton primary disabled={answering} onClick={() => answer("allow")}>
          Allow
        </CardButton>
      </div>
    </CardShell>
  );
}
