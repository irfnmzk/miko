import { useState } from "react";

import { approveComputerRequest, describeError, rejectComputerRequest } from "~/api/client";
import { setSessionError } from "~/state/sessions-store";

export function useAnswerComputerCard(requestId: string, sessionId: string) {
  const [busy, setBusy] = useState(false);

  async function answer(action: (requestId: string) => Promise<void>) {
    setBusy(true);
    try {
      await action(requestId);
    } catch (caught) {
      setSessionError(sessionId, describeError(caught, "Could not answer the card."));
    } finally {
      setBusy(false);
    }
  }

  return {
    busy,
    approve: () => void answer(approveComputerRequest),
    reject: () => void answer(rejectComputerRequest),
  };
}
