import { Dialog } from "@base-ui/react/dialog";

import { CommandDialogPopup } from "~/components/ui/command-dialog-popup";
import { FilePickerContent } from "~/features/files/file-picker-content";
import { closeFilePicker, useFilePickerStore } from "~/state/file-picker-store";

export function FilePickerDialog({
  sessionId,
  groupLabel,
}: {
  sessionId: string;
  groupLabel: string;
}) {
  const open = useFilePickerStore((state) => state.open);
  const generation = useFilePickerStore((state) => state.generation);
  return (
    <Dialog.Root
      open={open}
      onOpenChange={(nextOpen) => {
        if (!nextOpen) closeFilePicker();
      }}
    >
      <CommandDialogPopup aria-label="File picker">
        {open ? (
          <FilePickerContent
            key={`${sessionId}:${generation}`}
            sessionId={sessionId}
            groupLabel={groupLabel}
          />
        ) : null}
      </CommandDialogPopup>
    </Dialog.Root>
  );
}
