import { type FormEvent, useState } from "react";

import { describeError, saveSecret } from "~/api/client";
import type { Secret } from "~/api/types";
import {
  addedRow,
  fieldInputs,
  fieldsProblem,
  secretNameProblem,
  storedRows,
} from "~/features/vault/secret-form";
import { useSecretFieldRows } from "~/features/vault/use-secret-field-rows";
import { showAddSecret } from "~/state/vault-dialogs-store";
import { useVaultStore } from "~/state/vault-store";

function nameTaken(name: string, secrets: readonly Secret[]): boolean {
  return secrets.some((secret) => secret.name === name);
}

export function useSecretDialog(editing: Secret | null) {
  const secrets = useVaultStore((state) => state.vault.secrets);
  const [name, setName] = useState(editing?.name ?? "");
  const fields = useSecretFieldRows(() =>
    editing === null ? [addedRow([])] : storedRows(editing.fields),
  );
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  function problem(): string | null {
    if (editing === null) {
      const nameProblem = secretNameProblem(name);
      if (nameProblem !== null) return nameProblem;
      if (nameTaken(name, secrets)) return `${name} already exists. Edit it instead.`;
    }
    return fieldsProblem(fields.rows);
  }

  async function save() {
    setBusy(true);
    try {
      await saveSecret({ name, fields: fieldInputs(fields.rows) });
      fields.clearValues();
      showAddSecret(false);
    } catch (caught) {
      setError(describeError(caught, "Could not save the secret."));
    } finally {
      setBusy(false);
    }
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    if (busy) return;
    const found = problem();
    setError(found);
    if (found === null) void save();
  }

  return { editing: editing !== null, name, setName, fields, busy, error, submit };
}
