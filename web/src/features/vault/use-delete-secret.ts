import { useState } from "react";

import { deleteSecret, describeError } from "~/api/client";
import { showDeleteSecret, useVaultDialogsStore } from "~/state/vault-dialogs-store";

export function useDeleteSecret() {
  const secret = useVaultDialogsStore((state) => state.deleting);
  const [deleting, setDeleting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function confirm() {
    if (secret === null) return;
    setDeleting(true);
    setError(null);
    try {
      await deleteSecret(secret.id);
      showDeleteSecret(null);
    } catch (caught) {
      setError(describeError(caught, "Could not delete the secret."));
    } finally {
      setDeleting(false);
    }
  }

  return {
    secret,
    deleting,
    error,
    confirm: () => void confirm(),
    cancel: () => {
      setError(null);
      showDeleteSecret(null);
    },
  };
}
