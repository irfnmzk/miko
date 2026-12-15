import { Dialog } from "@base-ui/react/dialog";

import { Button } from "~/components/ui/button";
import { DialogFooter } from "~/components/ui/dialog-footer";
import { DialogHeader } from "~/components/ui/dialog-header";
import { DialogPanel } from "~/components/ui/dialog-panel";
import { DialogPopup } from "~/components/ui/dialog-popup";
import { DialogTitle } from "~/components/ui/dialog-title";
import { Spinner } from "~/components/ui/spinner";
import { ComputerAccessBox } from "~/features/computers/computer-access-box";
import { ComputerFields } from "~/features/computers/computer-fields";
import { isFormComplete, useAddComputer } from "~/features/computers/use-add-computer";
import { showAddComputer, useSettingsStore } from "~/state/settings-store";

function AddComputerForm() {
  const adding = useAddComputer();

  return (
    <form onSubmit={adding.submit}>
      <DialogHeader>
        <DialogTitle>Add a computer</DialogTitle>
      </DialogHeader>
      <DialogPanel>
        <ComputerAccessBox access={adding.access} />
        <ComputerFields form={adding.form} onChange={adding.change} />
        {adding.scan ? (
          <div className="flex flex-col gap-1 rounded-lg border border-border/60 bg-card/40 px-3 py-2.5">
            <span className="text-xs font-medium text-muted-foreground">Host fingerprint</span>
            <code className="font-mono text-xs break-all text-foreground select-text">
              {adding.scan.fingerprint}
            </code>
            <span className="text-xs text-muted-foreground">
              Check it matches ssh-keygen -lf on that computer before you trust it.
            </span>
          </div>
        ) : null}
        {adding.error ? (
          <p role="alert" className="text-sm text-destructive-foreground">
            {adding.error}
          </p>
        ) : null}
      </DialogPanel>
      <DialogFooter>
        <Dialog.Close render={<Button type="button" variant="outline" />}>Cancel</Dialog.Close>
        <Button type="submit" disabled={adding.busy || !isFormComplete(adding.form)}>
          {adding.busy ? <Spinner /> : null}
          {adding.scan ? "Trust and add" : "Continue"}
        </Button>
      </DialogFooter>
    </form>
  );
}

export function AddComputerDialog() {
  const open = useSettingsStore((state) => state.addingComputer);
  return (
    <Dialog.Root
      open={open}
      onOpenChange={(next) => {
        if (!next) showAddComputer(false);
      }}
    >
      <DialogPopup className="max-w-lg">{open ? <AddComputerForm /> : null}</DialogPopup>
    </Dialog.Root>
  );
}
