import { type FormEvent, useState } from "react";

import { addAgentAccount, describeError } from "~/api/client";

export interface AccountForm {
  label: string;
  key: string;
}

const emptyForm: AccountForm = { label: "", key: "" };

export function isAccountFormComplete(form: AccountForm): boolean {
  return form.label.trim() !== "" && form.key.trim() !== "";
}

export function useAddAccount(onAdded: () => void) {
  const [form, setForm] = useState<AccountForm>(emptyForm);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  function change(next: Partial<AccountForm>) {
    setForm((previous) => ({ ...previous, ...next }));
    setError(null);
  }

  async function add() {
    setBusy(true);
    setError(null);
    try {
      await addAgentAccount(form.label.trim(), form.key.trim());
      onAdded();
    } catch (caught) {
      setError(describeError(caught, "Could not add the account."));
    } finally {
      setBusy(false);
    }
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    if (busy || !isAccountFormComplete(form)) return;
    void add();
  }

  return { form, change, busy, error, submit };
}
