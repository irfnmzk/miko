import type { Item } from "~/api/types";
import { ItemApproval, ItemComputer, ItemConnection, ItemSecret, ItemSignIn } from "~/api/types";
import { ApprovalCard } from "~/features/cards/approval-card";
import { ComputerCard } from "~/features/cards/computer-card";
import { ConnectionCard } from "~/features/cards/connection-card";
import { QuestionCard } from "~/features/cards/question-card";
import { SecretCard } from "~/features/cards/secret-card";
import { SignInCard } from "~/features/cards/sign-in-card";

export function CardItem({ card }: { card: Item }) {
  if (card.kind === ItemApproval) return <ApprovalCard card={card} />;
  if (card.kind === ItemConnection) return <ConnectionCard card={card} />;
  if (card.kind === ItemComputer) return <ComputerCard card={card} />;
  if (card.kind === ItemSecret) return <SecretCard card={card} />;
  if (card.kind === ItemSignIn) return <SignInCard card={card} />;
  return <QuestionCard card={card} />;
}
