import type { Item } from "~/api/types";
import { ItemApproval } from "~/api/types";
import { ApprovalCard } from "~/features/cards/approval-card";
import { QuestionCard } from "~/features/cards/question-card";

export function CardItem({ card }: { card: Item }) {
  if (card.kind === ItemApproval) return <ApprovalCard card={card} />;
  return <QuestionCard card={card} />;
}
