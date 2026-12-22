import { Dialog } from "@base-ui/react/dialog";
import { useState } from "react";

import { Button } from "~/components/ui/button";
import { DialogFooter } from "~/components/ui/dialog-footer";
import { DialogHeader } from "~/components/ui/dialog-header";
import { DialogPanel } from "~/components/ui/dialog-panel";
import { DialogPopup } from "~/components/ui/dialog-popup";
import { DialogTitle } from "~/components/ui/dialog-title";
import { ToggleGroup } from "~/components/ui/toggle-group";
import { ToggleGroupItem } from "~/components/ui/toggle-group-item";
import { CopyBlock } from "~/features/computers/copy-block";
import {
  asUpdateRuntime,
  stepsFor,
  updateRuntimes,
  type UpdateRuntime,
} from "~/features/computers/image-update-steps";
import {
  type ShownImageUpdate,
  showImageUpdate,
  useComputerDialogsStore,
} from "~/state/computer-dialogs-store";

function UpdateSteps({ shown }: { shown: ShownImageUpdate }) {
  const [runtime, setRuntime] = useState<UpdateRuntime>("docker");
  const steps = stepsFor(shown.update, runtime);

  return (
    <>
      <DialogHeader>
        <DialogTitle>Update {shown.name}</DialogTitle>
      </DialogHeader>
      <DialogPanel>
        <p className="text-sm text-muted-foreground">
          {shown.name} runs an older computer image. Recreate it on the new one where it runs. Its
          home volume stays, so its bots keep their files, and it joins miko again by itself.
        </p>
        <ToggleGroup
          aria-label="Where it runs"
          value={[runtime]}
          onValueChange={(value: unknown[]) => {
            const next = asUpdateRuntime(value[0]);
            if (next !== null) setRuntime(next);
          }}
        >
          {updateRuntimes.map((choice) => (
            <ToggleGroupItem key={choice.value} value={choice.value}>
              {choice.label}
            </ToggleGroupItem>
          ))}
        </ToggleGroup>
        <ol className="flex flex-col gap-4">
          {steps.map((step, index) => (
            <li key={step.title}>
              <CopyBlock label={`${index + 1}. ${step.title}`} text={step.command} />
            </li>
          ))}
        </ol>
        <p className="text-xs text-muted-foreground">
          This row clears once {shown.name} reconnects on {shown.update.image}.
        </p>
      </DialogPanel>
      <DialogFooter>
        <Dialog.Close render={<Button type="button" />}>Done</Dialog.Close>
      </DialogFooter>
    </>
  );
}

export function ImageUpdateDialog() {
  const shown = useComputerDialogsStore((state) => state.imageUpdate);
  return (
    <Dialog.Root
      open={shown !== null}
      onOpenChange={(next) => {
        if (!next) showImageUpdate(null);
      }}
    >
      <DialogPopup className="max-w-2xl">
        {shown ? <UpdateSteps shown={shown} /> : null}
      </DialogPopup>
    </Dialog.Root>
  );
}
