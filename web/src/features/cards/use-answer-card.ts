import { useState } from "react";

import { answerCard, describeError } from "~/api/client";
import type { Item } from "~/api/types";
import { setSessionError, upsertItem } from "~/state/sessions-store";

export function useAnswerCard(card: Item, onAnswered?: () => void) {
  const [answering, setAnswering] = useState(false);

  async function answer(value: string) {
    if (answering) return;
    setAnswering(true);
    try {
      upsertItem(await answerCard(card.sessionId, card.id, value));
      onAnswered?.();
    } catch (error) {
      setAnswering(false);
      setSessionError(card.sessionId, describeError(error, "Could not answer the card."));
    }
  }

  return { answering, answer: (value: string) => void answer(value) };
}
