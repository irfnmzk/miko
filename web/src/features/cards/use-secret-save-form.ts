import { type FormEvent, useState } from "react";

import type { Item, SecretCard } from "~/api/types";
import {
  secretFormFields,
  secretFormInputs,
  secretFormProblem,
} from "~/features/cards/secret-form-fields";
import { useAnswerSecretCard } from "~/features/cards/use-answer-secret-card";

export function useSecretSaveForm(card: Item, secret: SecretCard) {
  const answering = useAnswerSecretCard(card.id, card.sessionId, secret.secret);
  const fields = secretFormFields(secret);
  const [values, setValues] = useState<Record<string, string>>({});
  const [problem, setProblem] = useState<string | null>(null);

  async function save() {
    const saved = await answering.save(secretFormInputs(fields, values));
    if (saved) setValues({});
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    if (answering.busy) return;
    const found = secretFormProblem(fields, values);
    setProblem(found);
    if (found === null) void save();
  }

  return {
    busy: answering.busy,
    fields,
    values,
    change: (name: string, value: string) =>
      setValues((current) => ({ ...current, [name]: value })),
    problem,
    submit,
    close: answering.reject,
  };
}
