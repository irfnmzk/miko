import { Dialog } from "@base-ui/react/dialog";

import type { Secret } from "~/api/types";
import { Button } from "~/components/ui/button";
import { DialogFooter } from "~/components/ui/dialog-footer";
import { DialogHeader } from "~/components/ui/dialog-header";
import { DialogPanel } from "~/components/ui/dialog-panel";
import { DialogPopup } from "~/components/ui/dialog-popup";
import { DialogTitle } from "~/components/ui/dialog-title";
import { Spinner } from "~/components/ui/spinner";
import { SecretFormFields } from "~/features/vault/secret-form-fields";
import { useSecretDialog } from "~/features/vault/use-secret-dialog";
import { showAddSecret, useVaultDialogsStore } from "~/state/vault-dialogs-store";

function SecretDialogForm({ editing }: { editing: Secret | null }) {
  const dialog = useSecretDialog(editing);

  return (
    <form onSubmit={dialog.submit} autoComplete="off">
      <DialogHeader>
        <DialogTitle>{editing === null ? "New secret" : `Edit ${editing.name}`}</DialogTitle>
      </DialogHeader>
      <DialogPanel>
        <SecretFormFields dialog={dialog} />
      </DialogPanel>
      <DialogFooter>
        <Dialog.Close render={<Button type="button" variant="outline" />}>Cancel</Dialog.Close>
        <Button type="submit" disabled={dialog.busy}>
          {dialog.busy ? <Spinner /> : null}
          Save
        </Button>
      </DialogFooter>
    </form>
  );
}

export function SecretDialog() {
  const adding = useVaultDialogsStore((state) => state.adding);
  const editing = useVaultDialogsStore((state) => state.editing);
  const open = adding || editing !== null;

  return (
    <Dialog.Root
      open={open}
      onOpenChange={(next) => {
        if (!next) showAddSecret(false);
      }}
    >
      <DialogPopup className="max-w-lg">
        {open ? <SecretDialogForm key={editing?.id ?? "new"} editing={editing} /> : null}
      </DialogPopup>
    </Dialog.Root>
  );
}
