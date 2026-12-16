import { type FormEvent, useState } from "react";

import type { Item, SecretCard } from "~/api/types";
import { useAnswerSecretCard } from "~/features/cards/use-answer-secret-card";
import { fieldInputs, fieldsProblem, requestedRows } from "~/features/vault/secret-form";
import { useSecretFieldRows } from "~/features/vault/use-secret-field-rows";

export function useSecretSaveForm(card: Item, secret: SecretCard) {
  const answering = useAnswerSecretCard(card.id, card.sessionId, secret.secret);
  const fields = useSecretFieldRows(() => requestedRows(secret.fields));
  const [problem, setProblem] = useState<string | null>(null);

  async function save() {
    const saved = await answering.save(fieldInputs(fields.rows));
    if (saved) fields.clearValues();
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    if (answering.busy) return;
    const found = fieldsProblem(fields.rows);
    setProblem(found);
    if (found === null) void save();
  }

  return { busy: answering.busy, fields, problem, submit, close: answering.reject };
}
