import { CardActions } from "~/features/cards/card-actions";
import { CardButton } from "~/features/cards/card-button";
import type { ApprovalAnswer } from "~/features/cards/card-labels";

export function ApprovalCardActions({
  answering,
  onAnswer,
}: {
  answering: boolean;
  onAnswer: (answer: ApprovalAnswer) => void;
}) {
  return (
    <CardActions>
      <CardButton primary disabled={answering} onClick={() => onAnswer("allow")}>
        Allow
      </CardButton>
      <CardButton disabled={answering} onClick={() => onAnswer("deny")}>
        Deny
      </CardButton>
    </CardActions>
  );
}
