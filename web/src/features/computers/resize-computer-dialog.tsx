import { Dialog } from "@base-ui/react/dialog";

import type { Computer } from "~/api/types";
import { Button } from "~/components/ui/button";
import { DialogFooter } from "~/components/ui/dialog-footer";
import { DialogHeader } from "~/components/ui/dialog-header";
import { DialogPanel } from "~/components/ui/dialog-panel";
import { DialogPopup } from "~/components/ui/dialog-popup";
import { DialogTitle } from "~/components/ui/dialog-title";
import { Spinner } from "~/components/ui/spinner";
import { SizeFields } from "~/features/computers/size-fields";
import { useResizeComputer } from "~/features/computers/use-resize-computer";
import { showResize, useComputerDialogsStore } from "~/state/computer-dialogs-store";
import { useComputersStore } from "~/state/computers-store";

function ResizeForm({ computer }: { computer: Computer }) {
  const resizing = useResizeComputer(computer);

  return (
    <form onSubmit={resizing.submit}>
      <DialogHeader>
        <DialogTitle>Resize {computer.name}</DialogTitle>
      </DialogHeader>
      <DialogPanel>
        <p className="text-sm text-muted-foreground">New limits apply right away.</p>
        <SizeFields form={resizing.size} onChange={resizing.changeSize} />
        <p className="text-xs text-muted-foreground">{resizing.room}</p>
        {resizing.error ? (
          <p role="alert" className="text-sm text-destructive-foreground">
            {resizing.error}
          </p>
        ) : null}
      </DialogPanel>
      <DialogFooter>
        <Dialog.Close render={<Button type="button" variant="outline" />}>Cancel</Dialog.Close>
        <Button type="submit" disabled={resizing.busy || !resizing.complete}>
          {resizing.busy ? <Spinner /> : null}
          Save
        </Button>
      </DialogFooter>
    </form>
  );
}

export function ResizeComputerDialog() {
  const resizingId = useComputerDialogsStore((state) => state.resizingId);
  const computer = useComputersStore((state) =>
    state.computers.find((each) => each.id === resizingId),
  );
  return (
    <Dialog.Root
      open={computer !== undefined}
      onOpenChange={(next) => {
        if (!next) showResize(null);
      }}
    >
      <DialogPopup className="max-w-md">
        {computer ? <ResizeForm key={computer.id} computer={computer} /> : null}
      </DialogPopup>
    </Dialog.Root>
  );
}
