import { type FormEvent, useState } from "react";

import type { Item } from "~/api/types";
import { useAnswerCard } from "~/features/cards/use-answer-card";

export function useQuestionAnswer(card: Item) {
  const { answering, answer } = useAnswerCard(card);
  const hasChoices = (card.card?.choices.length ?? 0) > 0;
  const [selected, setSelected] = useState<string | null>(null);
  const [writing, setWriting] = useState(!hasChoices);
  const [draft, setDraft] = useState("");
  const canSend = draft.trim().length > 0 && !answering;

  return {
    answering,
    selected,
    writing,
    draft,
    setDraft,
    canSend,
    choose: (choice: string) => {
      setSelected(choice);
      setWriting(false);
      answer(choice);
    },
    startWriting: () => {
      setSelected(null);
      setWriting(true);
    },
    submit: (event: FormEvent) => {
      event.preventDefault();
      if (canSend) answer(draft.trim());
    },
  };
}
