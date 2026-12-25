import { useEffect, type FormEvent } from "react";

import type { Item } from "~/api/types";
import { isPendingCard } from "~/features/cards/card-labels";
import { useAnswerCard } from "~/features/cards/use-answer-card";
import {
  clearQuestionRow,
  emptyChoiceQuestion,
  emptyWrittenQuestion,
  updateQuestionRow,
  useChatRowStateStore,
} from "~/state/chat-row-state-store";

export function useQuestionAnswer(card: Item) {
  const hasChoices = (card.card?.choices.length ?? 0) > 0;
  const question = useChatRowStateStore(
    (state) =>
      state.questions[card.id] ?? (hasChoices ? emptyChoiceQuestion : emptyWrittenQuestion),
  );
  const { answering, answer } = useAnswerCard(card, () => clearQuestionRow(card.id));
  const canSend = question.draft.trim().length > 0 && !answering;
  const pending = isPendingCard(card);

  useEffect(() => {
    if (!pending) clearQuestionRow(card.id);
  }, [card.id, pending]);

  return {
    answering,
    selected: question.selected,
    writing: question.writing,
    draft: question.draft,
    setDraft: (draft: string) => updateQuestionRow(card.id, hasChoices, { draft }),
    canSend,
    choose: (choice: string) => {
      updateQuestionRow(card.id, hasChoices, { selected: choice, writing: false });
      answer(choice);
    },
    startWriting: () => {
      updateQuestionRow(card.id, hasChoices, { selected: null, writing: true });
    },
    submit: (event: FormEvent) => {
      event.preventDefault();
      if (canSend) answer(question.draft.trim());
    },
  };
}
