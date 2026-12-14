import { useState } from "react";

import { answerTakeover, describeError } from "~/api/client";
import type { Item, TakeoverState } from "~/api/types";
import { closeBotComputer } from "~/state/bot-computer-store";
import { setSessionError } from "~/state/sessions-store";

export function useAnswerTakeover(request: Item) {
  const [answering, setAnswering] = useState(false);

  async function answer(state: TakeoverState) {
    if (answering) return;
    setAnswering(true);
    try {
      await answerTakeover(request.sessionId, request.id, state);
      closeBotComputer();
    } catch (error) {
      setAnswering(false);
      setSessionError(request.sessionId, describeError(error, "Could not answer the request."));
    }
  }

  return { answering, answer };
}
