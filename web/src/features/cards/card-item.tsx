import type { Item } from "~/api/types";
import { ItemApproval } from "~/api/types";
import { ApprovalCard } from "~/features/cards/approval-card";
import { isPendingCard } from "~/features/cards/card-labels";
import { QuestionCard } from "~/features/cards/question-card";
import { SettledCardRow } from "~/features/cards/settled-card-row";

export function CardItem({ card }: { card: Item }) {
  if (!isPendingCard(card)) return <SettledCardRow card={card} />;
  if (card.kind === ItemApproval) return <ApprovalCard card={card} />;
  return <QuestionCard card={card} />;
}
