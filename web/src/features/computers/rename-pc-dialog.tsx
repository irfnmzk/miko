import { Dialog } from "@base-ui/react/dialog";

import type { Computer } from "~/api/types";
import { Button } from "~/components/ui/button";
import { DialogFooter } from "~/components/ui/dialog-footer";
import { DialogHeader } from "~/components/ui/dialog-header";
import { DialogPanel } from "~/components/ui/dialog-panel";
import { DialogPopup } from "~/components/ui/dialog-popup";
import { DialogTitle } from "~/components/ui/dialog-title";
import { InputGroup, InputGroupInput } from "~/components/ui/input-group";
import { Spinner } from "~/components/ui/spinner";
import { useRenamePC } from "~/features/computers/use-rename-pc";
import { showRenamePC, useComputerDialogsStore } from "~/state/computer-dialogs-store";
import { useComputersStore } from "~/state/computers-store";

function RenamePCForm({ computer }: { computer: Computer }) {
  const renaming = useRenamePC(computer);

  return (
    <form onSubmit={renaming.submit}>
      <DialogHeader>
        <DialogTitle>Rename {computer.name}</DialogTitle>
      </DialogHeader>
      <DialogPanel>
        <label className="flex flex-col gap-1.5">
          <span className="text-label text-muted-foreground">Name</span>
          <InputGroup>
            <InputGroupInput
              autoFocus
              maxLength={40}
              value={renaming.name}
              onChange={(event) => renaming.setName(event.currentTarget.value)}
            />
          </InputGroup>
        </label>
        {renaming.error ? (
          <p role="alert" className="text-sm text-destructive-foreground">
            {renaming.error}
          </p>
        ) : null}
      </DialogPanel>
      <DialogFooter>
        <Dialog.Close render={<Button type="button" variant="outline" />}>Cancel</Dialog.Close>
        <Button type="submit" disabled={renaming.busy || !renaming.complete}>
          {renaming.busy ? <Spinner /> : null}
          Save
        </Button>
      </DialogFooter>
    </form>
  );
}

export function RenamePCDialog() {
  const renamingId = useComputerDialogsStore((state) => state.renamingId);
  const computer = useComputersStore((state) =>
    state.computers.find((each) => each.id === renamingId),
  );

  return (
    <Dialog.Root
      open={computer !== undefined}
      onOpenChange={(next) => {
        if (!next) showRenamePC(null);
      }}
    >
      <DialogPopup className="max-w-sm">
        {computer ? <RenamePCForm key={computer.id} computer={computer} /> : null}
      </DialogPopup>
    </Dialog.Root>
  );
}
