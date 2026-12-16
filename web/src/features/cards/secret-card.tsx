import type { Item } from "~/api/types";
import { SecretCardSave } from "~/api/types";
import { SecretSaveCard } from "~/features/cards/secret-save-card";
import { SecretUseCard } from "~/features/cards/secret-use-card";

export function SecretCard({ card }: { card: Item }) {
  const secret = card.secret;
  if (secret === undefined) return null;
  if (secret.action === SecretCardSave) return <SecretSaveCard card={card} secret={secret} />;
  return <SecretUseCard card={card} secret={secret} />;
}
