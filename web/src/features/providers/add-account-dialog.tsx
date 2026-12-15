import { Dialog } from "@base-ui/react/dialog";

import { Button } from "~/components/ui/button";
import { DialogFooter } from "~/components/ui/dialog-footer";
import { DialogHeader } from "~/components/ui/dialog-header";
import { DialogPanel } from "~/components/ui/dialog-panel";
import { DialogPopup } from "~/components/ui/dialog-popup";
import { DialogTitle } from "~/components/ui/dialog-title";
import { InputGroup, InputGroupInput } from "~/components/ui/input-group";
import { Spinner } from "~/components/ui/spinner";
import { isAccountFormComplete, useAddAccount } from "~/features/providers/use-add-account";

function AddAccountForm({ agent, onAdded }: { agent: string; onAdded: () => void }) {
  const adding = useAddAccount(onAdded);

  return (
    <form onSubmit={adding.submit}>
      <DialogHeader>
        <DialogTitle>Add a {agent} account</DialogTitle>
      </DialogHeader>
      <DialogPanel>
        <div className="flex flex-col gap-3">
          <label className="flex min-w-0 flex-col gap-1.5">
            <span className="text-xs font-medium text-muted-foreground">Name</span>
            <InputGroup>
              <InputGroupInput
                autoFocus
                value={adding.form.label}
                placeholder="kiro-01"
                spellCheck={false}
                autoCapitalize="off"
                onChange={(event) => adding.change({ label: event.currentTarget.value })}
              />
            </InputGroup>
          </label>
          <label className="flex min-w-0 flex-col gap-1.5">
            <span className="text-xs font-medium text-muted-foreground">API key</span>
            <InputGroup>
              <InputGroupInput
                type="password"
                autoComplete="off"
                value={adding.form.key}
                placeholder="ksk_…"
                spellCheck={false}
                onChange={(event) => adding.change({ key: event.currentTarget.value })}
              />
            </InputGroup>
          </label>
          <p className="text-xs text-muted-foreground">
            Make one under API keys in your {agent} account settings. miko checks it, then keeps it
            encrypted.
          </p>
        </div>
        {adding.error ? (
          <p role="alert" className="text-sm text-destructive-foreground">
            {adding.error}
          </p>
        ) : null}
      </DialogPanel>
      <DialogFooter>
        <Dialog.Close render={<Button type="button" variant="outline" />}>Cancel</Dialog.Close>
        <Button type="submit" disabled={adding.busy || !isAccountFormComplete(adding.form)}>
          {adding.busy ? <Spinner /> : null}
          Add
        </Button>
      </DialogFooter>
    </form>
  );
}

export function AddAccountDialog({
  agent,
  open,
  onClose,
  onAdded,
}: {
  agent: string;
  open: boolean;
  onClose: () => void;
  onAdded: () => void;
}) {
  return (
    <Dialog.Root
      open={open}
      onOpenChange={(next) => {
        if (!next) onClose();
      }}
    >
      <DialogPopup className="max-w-lg">
        {open ? <AddAccountForm agent={agent} onAdded={onAdded} /> : null}
      </DialogPopup>
    </Dialog.Root>
  );
}
