import { CardActions } from "~/features/cards/card-actions";
import { CardButton } from "~/features/cards/card-button";
import type { AllowChoice, ApprovalAnswer } from "~/features/cards/card-labels";

export function ApprovalCardActions({
  allow,
  answering,
  onAnswer,
}: {
  allow: AllowChoice;
  answering: boolean;
  onAnswer: (answer: ApprovalAnswer) => void;
}) {
  return (
    <CardActions>
      <CardButton primary disabled={answering} onClick={() => onAnswer(allow.answer)}>
        {allow.label}
      </CardButton>
      <CardButton disabled={answering} onClick={() => onAnswer("deny")}>
        Deny
      </CardButton>
    </CardActions>
  );
}
