import { useState } from "react";

import { approveSecretCard, describeError, rejectSecretCard, saveSecretCard } from "~/api/client";
import type { SecretFieldInput } from "~/api/types";
import { setSessionError } from "~/state/sessions-store";

export function useAnswerSecretCard(
  itemId: string,
  sessionId: string,
  secretName: string,
  onAnswered?: () => void,
) {
  const [busy, setBusy] = useState(false);

  async function answer(action: () => Promise<void>): Promise<boolean> {
    setBusy(true);
    try {
      await action();
      onAnswered?.();
      return true;
    } catch (caught) {
      setSessionError(sessionId, describeError(caught, "Could not answer the card."));
      return false;
    } finally {
      setBusy(false);
    }
  }

  return {
    busy,
    approve: (always: boolean) => void answer(() => approveSecretCard(itemId, always)),
    reject: () => void answer(() => rejectSecretCard(itemId)),
    save: (fields: SecretFieldInput[]) =>
      answer(() => saveSecretCard(itemId, { name: secretName, fields })),
  };
}
