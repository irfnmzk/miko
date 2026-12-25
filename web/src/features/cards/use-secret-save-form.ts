import { useEffect, type FormEvent } from "react";

import type { Item, SecretCard } from "~/api/types";
import { SecretCardPending } from "~/api/types";
import {
  secretFormFields,
  secretFormInputs,
  secretFormProblem,
} from "~/features/cards/secret-form-fields";
import { useAnswerSecretCard } from "~/features/cards/use-answer-secret-card";
import {
  clearSecretRow,
  emptySecret,
  updateSecretRow,
  useChatRowStateStore,
} from "~/state/chat-row-state-store";

export function useSecretSaveForm(card: Item, secret: SecretCard) {
  const form = useChatRowStateStore((state) => state.secrets[card.id] ?? emptySecret);
  const answering = useAnswerSecretCard(card.id, card.sessionId, secret.secret, () =>
    clearSecretRow(card.id),
  );
  const fields = secretFormFields(secret);

  useEffect(() => {
    if (secret.state !== SecretCardPending) clearSecretRow(card.id);
  }, [card.id, secret.state]);

  async function save() {
    await answering.save(secretFormInputs(fields, form.values));
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    if (answering.busy) return;
    const problem = secretFormProblem(fields, form.values);
    updateSecretRow(card.id, { problem });
    if (problem === null) void save();
  }

  return {
    busy: answering.busy,
    fields,
    values: form.values,
    change: (name: string, value: string) =>
      updateSecretRow(card.id, { values: { ...form.values, [name]: value } }),
    problem: form.problem,
    submit,
    close: answering.reject,
  };
}
