import { Dialog } from "@base-ui/react/dialog";

import { DialogPopup } from "~/components/ui/dialog-popup";
import { AddEndpointFlow } from "~/features/harnesses/miko/add-endpoint-flow";

export function AddEndpointDialog({ open, onClose }: { open: boolean; onClose: () => void }) {
  return (
    <Dialog.Root
      open={open}
      onOpenChange={(next) => {
        if (!next) onClose();
      }}
    >
      <DialogPopup className="max-w-lg">
        {open ? <AddEndpointFlow onDone={onClose} /> : null}
      </DialogPopup>
    </Dialog.Root>
  );
}
