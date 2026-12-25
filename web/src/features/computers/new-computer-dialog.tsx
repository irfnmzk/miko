import { Dialog } from "@base-ui/react/dialog";

import { Button } from "~/components/ui/button";
import { DialogFooter } from "~/components/ui/dialog-footer";
import { DialogHeader } from "~/components/ui/dialog-header";
import { DialogPanel } from "~/components/ui/dialog-panel";
import { DialogPopup } from "~/components/ui/dialog-popup";
import { DialogTitle } from "~/components/ui/dialog-title";
import { InputGroup, InputGroupInput } from "~/components/ui/input-group";
import { Spinner } from "~/components/ui/spinner";
import { MachinePicker } from "~/features/computers/machine-picker";
import { SizeFields } from "~/features/computers/size-fields";
import { useNewComputer } from "~/features/computers/use-new-computer";
import { showNewComputer, useComputerDialogsStore } from "~/state/computer-dialogs-store";

function NewComputerForm() {
  const creating = useNewComputer();

  return (
    <form onSubmit={creating.submit}>
      <DialogHeader>
        <DialogTitle>New computer</DialogTitle>
      </DialogHeader>
      <DialogPanel>
        <div className="flex flex-col gap-3">
          <label className="flex flex-col gap-1.5">
            <span className="text-label text-muted-foreground">Name</span>
            <InputGroup>
              <InputGroupInput
                autoFocus
                value={creating.name}
                placeholder="builds"
                spellCheck={false}
                autoCapitalize="off"
                onChange={(event) => creating.setName(event.currentTarget.value)}
              />
            </InputGroup>
          </label>
          <div className="flex flex-col gap-1.5">
            <span className="text-label text-muted-foreground">Machine</span>
            <MachinePicker
              machines={creating.machines}
              machineId={creating.machineId}
              onChange={creating.setMachineId}
            />
          </div>
          {creating.sized ? (
            <SizeFields form={creating.size} onChange={creating.changeSize} />
          ) : null}
          <p className="text-xs text-muted-foreground">{creating.room}</p>
        </div>
        {creating.error ? (
          <p role="alert" className="text-sm text-destructive-foreground">
            {creating.error}
          </p>
        ) : null}
      </DialogPanel>
      <DialogFooter>
        <Dialog.Close render={<Button type="button" variant="outline" />}>Cancel</Dialog.Close>
        <Button type="submit" disabled={creating.busy || !creating.complete}>
          {creating.busy ? <Spinner /> : null}
          Create
        </Button>
      </DialogFooter>
    </form>
  );
}

export function NewComputerDialog() {
  const open = useComputerDialogsStore((state) => state.creating);
  return (
    <Dialog.Root
      open={open}
      onOpenChange={(next) => {
        if (!next) showNewComputer(false);
      }}
    >
      <DialogPopup className="max-w-lg">{open ? <NewComputerForm /> : null}</DialogPopup>
    </Dialog.Root>
  );
}
